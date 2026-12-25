package main

// Armor sets the player has not got yet: several missing pieces tried together, because a bonus only shows with all of
// them on. Single pieces are the upgrades of optimize.go.

import (
	"slices"
	"sort"

	pb "simline/proto"
)

type setUpgrade struct {
	id, pieces int // the armor set, and how many of its pieces are worn then
	name       string
	gain       float64
	items      []upgrade // what is missing for that
}

const (
	maxMissing  = 3
	maxSetTries = 40
)

var hordeRaces = []string{"Orc", "Undead", "Tauren", "Troll", "WindshaperSkyborne"}
var allianceRaces = []string{"Human", "Dwarf", "NightElf", "Gnome", "HighOrderSkyborne"}

// Whether the character's side can get the item at all, and it comes from somewhere.
func (it *itemInfo) reachable(race string) bool {
	for _, s := range it.Sources {
		if s.Pvp == nil || s.Pvp.Faction == 0 || (s.Pvp.Faction == 2 && !slices.Contains(allianceRaces, race)) || (s.Pvp.Faction == 1 && !slices.Contains(hordeRaces, race)) {
			return true
		}
	}
	return false
}

func (o *optimizer) findSetUpgrades(cur set, res *outcome) error {
	if o.p.Goal == goalEstimate {
		return nil
	}
	listed := map[int32]bool{}
	for _, l := range o.p.Lists {
		for _, it := range l.owned() {
			listed[it.id] = true
		}
	}
	single := map[int32]float64{}
	for _, u := range res.upgrades {
		single[u.id] = u.gain
	}
	// Per armor set: what is there and what is not. Only sets the player has a piece of or a list names.
	own, wanted, all := map[int]map[int]int{}, map[int]bool{}, map[int][]*itemInfo{}
	for i := 0; i < o.owned; i++ {
		if id := o.info(i).SetId; id != 0 {
			if own[id] == nil {
				own[id] = map[int]int{}
			}
			// Where it is worn, or else the first free place.
			if slot := slices.Index(cur[:], i); slot >= 0 {
				own[id][slot] = i
				continue
			}
			for slot := range cur {
				if _, taken := own[id][slot]; !taken && o.fits(i, slot) {
					own[id][slot] = i
					break
				}
			}
		}
	}
	for _, it := range o.db.items {
		if it.SetId != 0 && it.usable(rules[o.char.class], o.char.level) && it.reachable(o.char.race) && (!o.p.noRaid || it.Quality <= 3) {
			all[it.SetId] = append(all[it.SetId], it)
			wanted[it.SetId] = wanted[it.SetId] || listed[it.Id]
		}
	}
	type try struct {
		s     set
		id    int
		new   []int // slots with a missing piece
		rough float64
	}
	var tries []try
	ids := make([]int, 0, len(all))
	for id := range all {
		if wanted[id] || len(own[id]) > 0 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	two := func(i int) bool { return i >= 0 && o.info(i).HandType == int(pb.HandType_HandTypeTwoHand) }
	for _, id := range ids {
		items := all[id]
		sort.Slice(items, func(a, b int) bool { return items[a].Id < items[b].Id })
		type piece struct {
			slot, index int
			loss        float64
		}
		best := map[int]piece{}
		for _, it := range items {
			if slices.ContainsFunc(o.pool[:o.owned], func(x ownedItem) bool { return x.id == it.Id }) {
				continue
			}
			for slot := range cur {
				if _, have := own[id][slot]; have {
					continue
				}
				o.pool = append(o.pool, ownedItem{id: it.Id, where: "x"})
				i := len(o.pool) - 1
				if !o.fits(i, slot) || (slot == sOff && two(cur[sMain])) || (slot == sMain && !two(i) && two(cur[sMain])) {
					o.pool = o.pool[:i]
					continue
				}
				p := piece{slot, i, -o.rough(i, slot)}
				if cur[slot] >= 0 {
					p.loss += o.rough(cur[slot], slot)
					if e := o.pool[cur[slot]].enchant; o.enchantFits(e, i) {
						o.pool[i].enchant = e
					}
				}
				if b, ok := best[slot]; !ok || p.loss < b.loss {
					best[slot] = p
				}
				break // a ring or a trinket needs one place only
			}
		}
		var missing []piece
		for _, p := range best {
			missing = append(missing, p)
		}
		sort.Slice(missing, func(a, b int) bool {
			return missing[a].loss < missing[b].loss || (missing[a].loss == missing[b].loss && missing[a].slot < missing[b].slot)
		})
		full, extra := cur, 0.0
		for slot, i := range own[id] {
			if full[slot] != i {
				if full[slot] >= 0 {
					extra += o.rough(full[slot], slot)
				}
				extra -= o.rough(i, slot)
				full[slot] = i
			}
		}
		for n := 1; n <= maxMissing && n <= len(missing); n++ {
			if n == 1 && listed[o.pool[missing[0].index].id] {
				continue // among the single upgrades already
			}
			for v, base := range []set{cur, full} {
				if v == 1 && full == cur {
					continue
				}
				t := try{s: base, id: id, rough: extra * float64(v)}
				for _, p := range missing[:n] {
					t.s[p.slot] = p.index
					t.new = append(t.new, p.slot)
					t.rough += p.loss
					if p.slot == sMain && two(p.index) {
						t.s[sOff] = -1
					}
				}
				if o.count(t.s, id) >= 2 && o.legal(t.s) {
					tries = append(tries, t)
				}
			}
		}
	}
	if len(tries) == 0 {
		return nil
	}
	// The ones that give up least by their stats first; far worse ones no bonus makes good.
	sort.SliceStable(tries, func(a, b int) bool { return tries[a].rough < tries[b].rough })
	tries = tries[:min(len(tries), maxSetTries)]
	sets := make([]set, len(tries))
	for i, t := range tries {
		sets[i] = t.s
	}
	if err := o.fillDatabase(); err != nil {
		return err
	}
	o.log("  %d Varianten mit fehlenden Set-Teilen", len(sets))
	_, vs, err := o.judge(cur, sets, 0.5, false)
	if err != nil {
		return err
	}
	pick := map[int]int{}
	for i, v := range vs {
		t := tries[i]
		alone := 0.0
		for _, slot := range t.new {
			alone = max(alone, single[o.pool[t.s[slot]].id])
		}
		if !better(v) || v.score < alone+clearBy {
			continue
		}
		// More to farm has to be worth it.
		value := func(k int) float64 { return vs[k].score - 0.5*float64(len(tries[k].new)) }
		if k, ok := pick[t.id]; !ok || value(i) > value(k) {
			pick[t.id] = i
		}
	}
	for id, k := range pick {
		t := tries[k]
		u := setUpgrade{id: id, pieces: o.count(t.s, id), name: o.info(t.s[t.new[0]]).SetName, gain: vs[k].score}
		for _, slot := range t.new {
			it := o.pool[t.s[slot]]
			u.items = append(u.items, upgrade{id: it.id, enchant: it.enchant, slot: slot, source: o.db.items[it.id].sourceText(o.db)})
		}
		res.setUpgrades = append(res.setUpgrades, u)
	}
	sort.Slice(res.setUpgrades, func(a, b int) bool { return res.setUpgrades[a].gain > res.setUpgrades[b].gain })
	res.setUpgrades = res.setUpgrades[:min(len(res.setUpgrades), 5)]
	return nil
}

func (o *optimizer) count(s set, id int) int {
	n := 0
	for _, i := range s {
		if i >= 0 && o.info(i).SetId == id {
			n++
		}
	}
	return n
}
