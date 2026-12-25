package main

// The specs of every class, captured from the sim's own preset builds, and what each class can wear.

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	pb "simline/proto"
)

type goal string

const (
	goalDPS      goal = "dps"
	goalThreat   goal = "threat"
	goalSurvival goal = "survival"
	goalBalanced goal = "balanced"
	goalEstimate goal = "estimate" // by stat weights, no sim
)

type weights struct {
	Stats          map[string]float64
	Mh, Oh, Ranged float64
	stats          map[int]float64
}

type list struct {
	Name  string
	Items [][3]int32
}

func (l list) owned() []ownedItem {
	var out []ownedItem
	for _, i := range l.Items {
		out = append(out, ownedItem{id: i[0], enchant: i[1], suffix: i[2]})
	}
	return out
}

type profile struct {
	Cls, Key, Name, Request, Talents, Build string
	Tree                                    int
	Hands                                   []string // two, dual, shield, frill
	Goal                                    goal
	Weights                                 weights
	Lists                                   []list
	MainTypes, OffTypes                     []int
	noRaid                                  bool // for somebody who runs dungeons
}

func (p *profile) hand(h string) bool {
	for _, x := range p.Hands {
		if x == h {
			return true
		}
	}
	return false
}

func loadProfiles() ([]*profile, map[string]json.RawMessage, error) {
	data, err := files.ReadFile("embed/bundle.json.gz")
	if err != nil {
		return nil, nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	if data, err = io.ReadAll(z); err != nil {
		return nil, nil, err
	}
	var b struct {
		Profiles []*profile
		Requests map[string]json.RawMessage
	}
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, nil, err
	}
	for _, p := range b.Profiles {
		p.Weights.stats = map[int]float64{}
		for k, v := range p.Weights.Stats {
			n, err := strconv.Atoi(k)
			if err != nil {
				return nil, nil, err
			}
			p.Weights.stats[n] = v
		}
		if p.Goal != goalEstimate && b.Requests[p.Request] == nil {
			return nil, nil, fmt.Errorf("Vorlage %s fehlt", p.Request)
		}
	}
	return b.Profiles, b.Requests, nil
}

// WoWSims' own files on GitHub for the specs that have them as plain JSON, read for exactly the sim's version.
var liveLists = map[string]map[string]string{
	"prot": {"BiS Ausgewogen": "protection_gear_sets_bis_balanced.gear.json", "BiS Offensiv": "protection_gear_sets_bis_offensive.gear.json",
		"Pre-BiS Ausgewogen": "protection_gear_sets_prebis_balanced.gear.json", "Pre-BiS Offensiv": "protection_gear_sets_prebis_offensive.gear.json"},
	"fury":   {"BiS": "dps_gear_sets_bis_fury.gear.json", "Pre-BiS": "dps_gear_sets_prebis_fury.gear.json"},
	"fury2h": {"BiS": "dps_gear_sets_bis_fury_2h.gear.json", "Pre-BiS": "dps_gear_sets_prebis_fury_2h.gear.json"},
	"arms":   {"BiS": "dps_gear_sets_bis_arms.gear.json", "Pre-BiS": "dps_gear_sets_prebis_arms.gear.json"},
}
var liveRotations = map[string]string{"prot": "protection_apls_default.apl.json", "fury": "dps_apls_fury.apl.json", "fury2h": "dps_apls_fury_2h.apl.json", "arms": "dps_apls_arms.apl.json"}

func liveKey(p *profile) string { return strings.TrimSuffix(p.Build, "_") }

// Points per talent, for the distance between two builds.
func talentDistance(a, b string) int {
	x, y := strings.Split(a, "-"), strings.Split(b, "-")
	d := 0
	at := func(t []string, i, j int) int {
		if i < len(t) && j < len(t[i]) {
			return int(t[i][j] - '0')
		}
		return 0
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 20; j++ {
			d += abs(at(x, i, j) - at(y, i, j))
		}
	}
	return d
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

type plan struct {
	p       *profile
	talents string
	own     bool
	watch   func(fight, state string) // told about every fight
}

// The specs of a character, those it has talents for first. Its own talents go to the build closest to them, as the
// rotation of a build that plays differently would not fit.
func plansFor(all []*profile, c *character) []plan {
	closest := map[int]string{}
	for tree, t := range c.talents {
		best := -1
		for _, p := range all {
			if p.Cls != c.class || p.Tree != tree {
				continue
			}
			if d := talentDistance(p.Talents, t); best < 0 || d < best {
				best, closest[tree] = d, p.Build
			}
		}
	}
	var out []plan
	for _, p := range all {
		if p.Cls != c.class {
			continue
		}
		x := plan{p: p, talents: p.Talents}
		if t := c.talents[p.Tree]; t != "" && closest[p.Tree] == p.Build {
			x.talents, x.own = t, true
		}
		out = append(out, x)
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].own != out[b].own {
			return out[a].own
		}
		return false
	})
	return out
}

type gearRule struct {
	class  pb.Class
	armor  int
	one    string // weapon types it can use in one hand
	two    string
	ranged string
	shield bool
}

// As sim/core/character_constants.go in wowsims/forever: axe, dagger, fist, mace, polearm, staff, sword.
var rules = map[string]gearRule{
	"WARRIOR": {pb.Class_ClassWarrior, 4, "adfms", "amptss", "bcgt", true},
	"PALADIN": {pb.Class_ClassPaladin, 4, "ams", "amps", "L", true},
	"HUNTER":  {pb.Class_ClassHunter, 3, "adfs", "apts", "bcg", false},
	"ROGUE":   {pb.Class_ClassRogue, 2, "adfms", "", "bcgt", false},
	"PRIEST":  {pb.Class_ClassPriest, 1, "dm", "t", "w", false},
	"SHAMAN":  {pb.Class_ClassShaman, 3, "adfm", "amt", "T", true},
	"MAGE":    {pb.Class_ClassMage, 1, "ds", "t", "w", false},
	"WARLOCK": {pb.Class_ClassWarlock, 1, "ds", "t", "w", false},
	"DRUID":   {pb.Class_ClassDruid, 2, "dfm", "mpt", "I", false},
}

var weaponLetter = map[int]string{1: "a", 2: "d", 3: "f", 4: "m", 6: "p", 8: "t", 9: "s"}
var rangedLetter = map[int]string{1: "b", 2: "c", 3: "g", 4: "t", 5: "w", 6: "I", 7: "L", 8: "T"}

func (it *itemInfo) usable(r gearRule, level int) bool {
	if it.ReqLvl > level {
		return false
	}
	if len(it.ClassAllowlist) > 0 {
		ok := false
		for _, c := range it.ClassAllowlist {
			ok = ok || c == int(r.class)
		}
		if !ok {
			return false
		}
	}
	switch pb.ItemType(it.Type) {
	case pb.ItemType_ItemTypeWeapon:
		switch pb.WeaponType(it.WeaponType) {
		case pb.WeaponType_WeaponTypeShield:
			return r.shield
		case pb.WeaponType_WeaponTypeOffHand:
			return true
		}
		l := weaponLetter[it.WeaponType]
		if l == "" {
			return false
		}
		if it.HandType == int(pb.HandType_HandTypeTwoHand) {
			return strings.Contains(r.two, l)
		}
		return strings.Contains(r.one, l)
	case pb.ItemType_ItemTypeRanged:
		l := rangedLetter[it.RangedWeaponType]
		return l != "" && strings.Contains(r.ranged, l)
	}
	// Mail from level 40 is the game's own rule on the item; an item in the bags the class can never wear is left out.
	return it.Type != 0 && it.ArmorType <= r.armor
}
