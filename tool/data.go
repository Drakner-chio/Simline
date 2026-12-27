package main

// The character the addon exports, and the item database the sim serves.

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	pb "simline/proto"

	"google.golang.org/protobuf/encoding/protojson"
)

const slotCount = 17

// WoW inventory slot of each sim slot.
var wowSlot = [slotCount]int{1, 2, 3, 15, 5, 9, 10, 6, 7, 8, 11, 12, 13, 14, 16, 17, 18}

const (
	sHead = iota
	sNeck
	sShoulder
	sBack
	sChest
	sWrist
	sHands
	sWaist
	sLegs
	sFeet
	sFinger1
	sFinger2
	sTrinket1
	sTrinket2
	sMain
	sOff
	sRanged
)

type ownedItem struct {
	id, enchant, suffix int32
	where               string // e<slot>, b, k
}

type character struct {
	key, name, class, race string
	level                  int
	professions            []string
	talents                map[int]string // by talent tree
	active                 string
	items                  []ownedItem
	bankSeen               bool
	version                string   // of the addon's job: a newer one is another job, so new abilities are not hidden by an old result
	raidBuffs, groupBuffs  []string // ticked for the raid and for dungeons; nil: the usual ones
	specs, fights          []string // what the player ticked; empty: everything
	owned                  string   // what is owned, wherever it is, as the addon writes it too
	signature              string   // everything that changes the result
}

var exportRe = regexp.MustCompile(`"(SIMLINE1;[^"]*)"`)

func parseExports(saved string) []*character {
	var out []*character
	for _, m := range exportRe.FindAllStringSubmatch(saved, -1) {
		if c := parseExport(m[1]); c != nil {
			out = append(out, c)
		}
	}
	return out
}

func parseExport(s string) *character {
	c := &character{talents: map[int]string{}}
	var sig []string
	for _, part := range strings.Split(s, ";")[1:] {
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if k != "t" && k != "active" && k != "items" && k != "bank" && k != "key" && k != "name" && k != "n" && k != "ic" {
			if !strings.HasSuffix(part, "=") {
				sig = append(sig, part)
			}
		}
		switch {
		case k == "key":
			c.key = v
		case k == "name":
			c.name = v
		case k == "class":
			c.class = v
		case k == "race":
			c.race = v
		case k == "active":
			c.active = v
		case k == "level":
			c.level, _ = strconv.Atoi(v)
		case k == "v":
			c.version = v
		case k == "want" && v != "":
			c.specs = strings.Split(v, ",")
		case k == "fights" && v != "":
			c.fights = strings.Split(v, ",")
		case k == "rb" && v != "":
			c.raidBuffs = strings.Split(v, ",") // "none" is a list without any buff in it
		case k == "db" && v != "":
			c.groupBuffs = strings.Split(v, ",")
		case k == "bank":
			c.bankSeen = v == "1"
		case k == "prof":
			for _, p := range strings.Split(v, ",") {
				if p != "" {
					c.professions = append(c.professions, p)
				}
			}
		case strings.HasPrefix(k, "tal."):
			if n, err := strconv.Atoi(k[4:]); err == nil && v != "" {
				c.talents[n] = v
			}
		case k == "items":
			for _, e := range strings.Split(v, ",") {
				f := strings.Split(e, ":")
				if len(f) != 4 {
					continue
				}
				id, err := strconv.Atoi(f[0])
				if err != nil || id == 0 {
					continue
				}
				en, _ := strconv.Atoi(f[1])
				su, _ := strconv.Atoi(f[2])
				c.items = append(c.items, ownedItem{int32(id), int32(en), int32(su), f[3]})
			}
		}
	}
	if c.key == "" || c.class == "" {
		return nil
	}
	// Putting something on or into the bank is no reason to sim again.
	keys := make([]string, len(c.items))
	for i, it := range c.items {
		keys[i] = fmt.Sprintf("%d:%d:%d", it.id, it.enchant, it.suffix)
	}
	sort.Strings(keys)
	c.owned = strings.Join(keys, ",")
	c.signature = strings.Join(sig, ";") + ";" + c.owned
	return c
}

// The export again, without the character's name and realm.
func (c *character) anonymous() string {
	var items, talents []string
	for _, it := range c.items {
		items = append(items, fmt.Sprintf("%d:%d:%d:%s", it.id, it.enchant, it.suffix, it.where))
	}
	for t := 1; t <= 3; t++ {
		if c.talents[t] != "" {
			talents = append(talents, fmt.Sprintf("tal.%d=%s", t, c.talents[t]))
		}
	}
	bank := 0
	if c.bankSeen {
		bank = 1
	}
	return fmt.Sprintf("SIMLINE1;key=x;class=%s;race=%s;level=%d;prof=%s;%s;v=%s;want=%s;fights=%s;rb=%s;db=%s;bank=%d;items=%s", c.class, c.race, c.level,
		strings.Join(c.professions, ","), strings.Join(talents, ";"), c.version, strings.Join(c.specs, ","), strings.Join(c.fights, ","),
		strings.Join(c.raidBuffs, ","), strings.Join(c.groupBuffs, ","), bank, strings.Join(items, ","))
}

// What was ticked, as the addon writes it: it compares this with its own ticks.
func (c *character) ticked() string {
	if len(c.specs) == 0 && len(c.fights) == 0 {
		return ""
	}
	s := strings.Join(c.specs, ",") + "|" + strings.Join(c.fights, ",")
	if len(c.raidBuffs)+len(c.groupBuffs) > 0 {
		s += "|" + strings.Join(c.raidBuffs, ",") + "|" + strings.Join(c.groupBuffs, ",")
	}
	return s
}

// The fights that are simmed for a spec.
func (c *character) fightsFor(p *profile) []string {
	var out []string
	if c.wantsFight("raid") {
		out = append(out, "raid")
	}
	for _, s := range dungeon {
		// Unless asked for: one fight is enough for a tank who only wants to survive.
		if c.wantsFight(s.Key) && (len(c.fights) > 0 || p.Goal != goalSurvival) {
			out = append(out, s.Key)
		}
	}
	return out
}

func (c *character) wantsFight(key string) bool {
	return len(c.fights) == 0 || slices.Contains(c.fights, key)
}

type itemSource struct {
	Crafted *struct{ Profession, SpellId int }
	Drop    *struct {
		NpcId, ZoneId int
		OtherName     string
	}
	Quest *struct {
		Name   string
		ZoneId int
	}
	SoldBy *struct {
		NpcName string
		ZoneId  int
	}
	Rep *struct{ RepFactionId int }
	Pvp *struct{ Faction int }
}

type itemInfo struct {
	Id                 int32
	Name               string
	Type               int
	ArmorType          int
	WeaponType         int
	HandType           int
	RangedWeaponType   int
	ReqLvl             int
	Quality            int
	Unique             bool
	LimitCategory      int
	LimitQuantity      int
	ClassAllowlist     []int
	SetId              int
	SetName            string
	Sources            []itemSource
	ItemEffects        []json.RawMessage
	RequiredProfession int
	ScalingOptions     map[string]struct {
		Stats          map[string]float64
		UnroundedDps   float64
		Ilvl           int
		RandPropPoints int
	}
	raw json.RawMessage
}

type database struct {
	items                     map[int32]*itemInfo
	enchants                  map[int32][]json.RawMessage
	enchantName               map[int32]string
	suffixes                  map[int32]json.RawMessage
	suffixStats, enchantStats map[int32][]float64
	rpp                       []json.RawMessage
	zones, npcs, factions     map[int]string
}

func loadDatabase(data []byte) (*database, error) {
	var in struct {
		Items, Enchants, RandomSuffixes, ItemEffectRandPropPoints []json.RawMessage
		Zones, Npcs, Factions                                     []struct {
			Id   int
			Name string
		}
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("Item-Datenbank: %w", err)
	}
	db := &database{items: map[int32]*itemInfo{}, enchants: map[int32][]json.RawMessage{}, enchantName: map[int32]string{}, suffixes: map[int32]json.RawMessage{}, suffixStats: map[int32][]float64{}, enchantStats: map[int32][]float64{},
		rpp: in.ItemEffectRandPropPoints, zones: map[int]string{}, npcs: map[int]string{}, factions: map[int]string{}}
	for _, r := range in.Items {
		it := &itemInfo{raw: r}
		if err := json.Unmarshal(r, it); err != nil {
			return nil, fmt.Errorf("Item-Datenbank: %w", err)
		}
		db.items[it.Id] = it
	}
	for _, r := range in.Enchants {
		var e struct {
			EffectId  int32
			Name      string
			UnitStats struct{ Stats []float64 }
		}
		if json.Unmarshal(r, &e) == nil {
			db.enchants[e.EffectId] = append(db.enchants[e.EffectId], r)
			db.enchantName[e.EffectId] = e.Name
			db.enchantStats[e.EffectId] = e.UnitStats.Stats
		}
	}
	for _, r := range in.RandomSuffixes {
		var e struct {
			Id        int32
			UnitStats struct{ Stats []float64 }
		}
		if json.Unmarshal(r, &e) == nil {
			db.suffixes[e.Id] = r
			db.suffixStats[e.Id] = e.UnitStats.Stats
		}
	}
	for _, z := range in.Zones {
		db.zones[z.Id] = z.Name
	}
	for _, z := range in.Npcs {
		db.npcs[z.Id] = z.Name
	}
	for _, z := range in.Factions {
		db.factions[z.Id] = z.Name
	}
	if len(db.items) == 0 {
		return nil, fmt.Errorf("Item-Datenbank ist leer")
	}
	return db, nil
}

var lenient = protojson.UnmarshalOptions{DiscardUnknown: true}

// Adds the items, their enchants and suffixes to the request's own database, which the server reads.
func (db *database) addTo(sd *pb.SimDatabase, items []ownedItem) error {
	haveI, haveE, haveS := map[int32]bool{}, map[int32]bool{}, map[int32]bool{}
	for _, i := range sd.Items {
		haveI[i.Id] = true
	}
	for _, i := range sd.RandomSuffixes {
		haveS[i.Id] = true
	}
	for _, o := range items {
		if it := db.items[o.id]; it != nil && !haveI[o.id] {
			x := &pb.SimItem{}
			if err := lenient.Unmarshal(it.raw, x); err != nil {
				return fmt.Errorf("Item %d: %w", o.id, err)
			}
			sd.Items, haveI[o.id] = append(sd.Items, x), true
		}
		if o.enchant != 0 && !haveE[o.enchant] {
			haveE[o.enchant] = true
			for _, r := range db.enchants[o.enchant] {
				x := &pb.SimEnchant{}
				if err := lenient.Unmarshal(r, x); err != nil {
					return fmt.Errorf("Verzauberung %d: %w", o.enchant, err)
				}
				sd.Enchants = append(sd.Enchants, x)
			}
		}
		if r := db.suffixes[o.suffix]; r != nil && !haveS[o.suffix] {
			x := &pb.ItemRandomSuffix{}
			if err := lenient.Unmarshal(r, x); err != nil {
				return err
			}
			sd.RandomSuffixes, haveS[o.suffix] = append(sd.RandomSuffixes, x), true
		}
	}
	sd.ItemEffectRandPropPoints = nil
	for _, r := range db.rpp {
		x := &pb.ItemEffectRandPropPoints{}
		if err := lenient.Unmarshal(r, x); err != nil {
			return err
		}
		sd.ItemEffectRandPropPoints = append(sd.ItemEffectRandPropPoints, x)
	}
	return nil
}

// Rough worth of an item by stat weights, with its suffix and enchant. Effects and set bonuses do not count.
func (db *database) score(o ownedItem, w *weights, slot int) float64 {
	it := db.items[o.id]
	opt := it.ScalingOptions["0"]
	total := 0.0
	for k, v := range opt.Stats {
		n, _ := strconv.Atoi(k)
		total += v * w.stats[n]
	}
	switch slot {
	case sMain:
		total += opt.UnroundedDps * w.Mh
	case sOff:
		total += opt.UnroundedDps * w.Oh
	case sRanged:
		total += opt.UnroundedDps * w.Ranged
	}
	for n, v := range db.suffixStats[o.suffix] {
		total += math.Floor(v*float64(opt.RandPropPoints)/10000) * w.stats[n]
	}
	for n, v := range db.enchantStats[o.enchant] {
		total += v * w.stats[n]
	}
	return total
}

func (it *itemInfo) sourceText(db *database) string {
	join := func(a, b string) string {
		if a != "" && b != "" {
			return a + " (" + b + ")"
		}
		return a + b
	}
	for _, s := range it.Sources {
		switch {
		case s.Drop != nil:
			n := db.npcs[s.Drop.NpcId]
			if n == "" {
				n = s.Drop.OtherName
			}
			return join(n, db.zones[s.Drop.ZoneId])
		case s.Quest != nil:
			return join("Quest: "+s.Quest.Name, db.zones[s.Quest.ZoneId])
		case s.Crafted != nil:
			return "Hergestellt: " + strings.TrimPrefix(pb.Profession(s.Crafted.Profession).String(), "Profession")
		case s.SoldBy != nil:
			return join("Händler: "+s.SoldBy.NpcName, db.zones[s.SoldBy.ZoneId])
		case s.Rep != nil:
			return "Ruf: " + db.factions[s.Rep.RepFactionId]
		case s.Pvp != nil:
			return "PvP"
		}
	}
	return ""
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return s
}
