package main

// Finds the best set out of what the character owns: starts from a sensible set, sims every swap, takes the swaps
// that help, and repeats until none does. Nothing is chosen by item level or weights alone, those only pick the start.

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	pb "simline/proto"

	"google.golang.org/protobuf/proto"
)

// A set by index into the pool of items, -1 for an empty slot.
type set [slotCount]int

func emptySet() set {
	var s set
	for i := range s {
		s[i] = -1
	}
	return s
}

type optimizer struct {
	sim    *simClient
	db     *database
	char   *character
	p      *profile
	base   *pb.RaidSimRequest
	pool   []ownedItem
	log    func(string, ...any)
	hp     map[string]float64
	scores map[[2]int]float64
	opts   map[int][]int
	pairs  [][2]int
	fast   bool
	from   *set // a good set to start from
	owned  int  // pool[:owned] is owned, the rest comes from the lists
}

type verdict struct {
	score, err    float64 // percent, higher is better
	dps, threat   float64 // change in percent
	taken, health float64
}

func (o *optimizer) spec(s set) *pb.EquipmentSpec {
	e := &pb.EquipmentSpec{}
	enchanter := false
	for _, p := range o.char.professions {
		enchanter = enchanter || p == "Enchanting"
	}
	for slot, i := range s {
		x := &pb.ItemSpec{}
		if i >= 0 {
			it := o.pool[i]
			x.Id, x.Enchant, x.RandomSuffix = it.id, it.enchant, it.suffix
			if o.db.suffixes[it.suffix] == nil {
				x.RandomSuffix = 0
			}
			if len(o.db.enchants[it.enchant]) == 0 || (!enchanter && (slot == sFinger1 || slot == sFinger2)) {
				x.Enchant = 0
			}
		}
		e.Items = append(e.Items, x)
	}
	return e
}

func (o *optimizer) identity(s set) string {
	id := make([]string, slotCount)
	for slot, i := range s {
		if i >= 0 {
			it := o.pool[i]
			id[slot] = fmt.Sprintf("%d:%d:%d", it.id, it.enchant, it.suffix)
		}
	}
	for _, a := range []int{sFinger1, sTrinket1} {
		if id[a] > id[a+1] {
			id[a], id[a+1] = id[a+1], id[a]
		}
	}
	return strings.Join(id, ",")
}

func (o *optimizer) info(i int) *itemInfo { return o.db.items[o.pool[i].id] }

func (o *optimizer) fits(i, slot int) bool {
	it := o.info(i)
	switch pb.ItemType(it.Type) {
	case pb.ItemType_ItemTypeFinger:
		return slot == sFinger1 || slot == sFinger2
	case pb.ItemType_ItemTypeTrinket:
		return slot == sTrinket1 || slot == sTrinket2
	case pb.ItemType_ItemTypeRanged:
		return slot == sRanged
	case pb.ItemType_ItemTypeWeapon:
		if slot == sMain {
			return o.mainHand(it)
		}
		return slot == sOff && o.offHand(it) != ""
	}
	// Head .. feet: item types 1-10 in the order of the slots.
	return it.Type >= 1 && it.Type <= 10 && slot == it.Type-1
}

// No copy twice, unique items and limited groups only as often as allowed.
func (o *optimizer) legal(s set) bool {
	used := map[int]bool{}
	ids := map[int32]int{}
	groups := map[int]int{}
	for slot, i := range s {
		if i < 0 {
			continue
		}
		it := o.info(i)
		if used[i] || !o.fits(i, slot) {
			return false
		}
		used[i] = true
		ids[it.Id]++
		if it.Unique && ids[it.Id] > 1 {
			return false
		}
		if it.LimitCategory != 0 {
			groups[it.LimitCategory]++
			if groups[it.LimitCategory] > max(it.LimitQuantity, 1) {
				return false
			}
		}
	}
	return true
}

func (o *optimizer) mainHand(it *itemInfo) bool {
	if it.Type != int(pb.ItemType_ItemTypeWeapon) || it.WeaponType == int(pb.WeaponType_WeaponTypeShield) || it.WeaponType == int(pb.WeaponType_WeaponTypeOffHand) {
		return false
	}
	switch pb.HandType(it.HandType) {
	case pb.HandType_HandTypeTwoHand:
		return o.p.hand("two")
	case pb.HandType_HandTypeMainHand, pb.HandType_HandTypeOneHand:
		return len(o.p.Hands) > 1 || !o.p.hand("two")
	}
	return false
}

// What an item is in the off hand for this spec: dual, shield, frill or nothing.
func (o *optimizer) offHand(it *itemInfo) string {
	kind := ""
	switch {
	case it.WeaponType == int(pb.WeaponType_WeaponTypeShield):
		kind = "shield"
	case it.WeaponType == int(pb.WeaponType_WeaponTypeOffHand):
		kind = "frill"
	case it.HandType == int(pb.HandType_HandTypeOffHand) || it.HandType == int(pb.HandType_HandTypeOneHand):
		kind = "dual"
	}
	if kind != "" && o.p.hand(kind) {
		return kind
	}
	return ""
}

func typeOK(types []int, it *itemInfo) bool {
	for _, t := range types {
		if t == it.WeaponType {
			return true
		}
	}
	return len(types) == 0
}

func (o *optimizer) rough(i, slot int) float64 {
	k := [2]int{i, slot}
	if v, ok := o.scores[k]; ok {
		return v
	}
	v := o.db.score(o.pool[i], &o.p.Weights, slot)
	o.scores[k] = v
	return v
}

// The owned items that fit a slot, best rough score first. Items with an effect stay in whatever their stats say.
func (o *optimizer) options(slot int) []int {
	if v, ok := o.opts[slot]; ok {
		return v
	}
	var out []int
	for i := range o.pool[:o.owned] {
		if o.fits(i, slot) {
			out = append(out, i)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return o.rough(out[a], slot) > o.rough(out[b], slot) })
	var kept []int
	seen := map[string]int{}
	for n, i := range out {
		it := o.pool[i]
		k := fmt.Sprint(it.id, ":", it.enchant, ":", it.suffix)
		seen[k]++
		limit := 1
		if slot >= sFinger1 && slot <= sOff {
			limit = 2
		}
		special := len(o.info(i).ItemEffects) > 0 || o.info(i).SetId != 0
		if seen[k] <= limit && (n < 8 || (special && n < 16)) {
			kept = append(kept, i)
		}
	}
	o.opts[slot] = kept
	return kept
}

// Main and off hand together, best rough score first: a two-hander leaves the off hand empty.
func (o *optimizer) weapons() [][2]int {
	if o.pairs != nil {
		return o.pairs
	}
	o.pairs = [][2]int{}
	pair := func(types bool) {
		for _, m := range o.options(sMain) {
			it := o.info(m)
			if types && !typeOK(o.p.MainTypes, it) {
				continue
			}
			if it.HandType == int(pb.HandType_HandTypeTwoHand) {
				o.pairs = append(o.pairs, [2]int{m, -1})
				continue
			}
			found := false
			for _, f := range o.options(sOff) {
				s := emptySet()
				s[sMain], s[sOff] = m, f
				if (types && o.offHand(o.info(f)) == "dual" && !typeOK(o.p.OffTypes, o.info(f))) || !o.legal(s) {
					continue
				}
				found = true
				o.pairs = append(o.pairs, [2]int{m, f})
			}
			if !found {
				o.pairs = append(o.pairs, [2]int{m, -1})
			}
		}
	}
	// A dagger build falls back to other weapons when there are no daggers.
	if pair(true); len(o.pairs) == 0 {
		pair(false)
	}
	value := func(p [2]int) float64 {
		v := o.rough(p[0], sMain)
		if p[1] >= 0 {
			v += o.rough(p[1], sOff)
		}
		return v
	}
	sort.SliceStable(o.pairs, func(a, b int) bool { return value(o.pairs[a]) > value(o.pairs[b]) })
	return o.pairs
}

func (o *optimizer) startSet() set {
	s := emptySet()
	if w := o.weapons(); len(w) > 0 {
		s[sMain], s[sOff] = w[0][0], w[0][1]
	}
	for slot := range s {
		if slot == sMain || slot == sOff {
			continue
		}
		for _, i := range o.options(slot) {
			t := s
			t[slot] = i
			if o.legal(t) {
				s = t
				break
			}
		}
	}
	return s
}

// What the character wears, if this profile can fight in it.
func (o *optimizer) wornSet() (set, bool) {
	s := emptySet()
	for i, it := range o.pool[:o.owned] {
		if !strings.HasPrefix(it.where, "e") {
			continue
		}
		for slot, w := range wowSlot {
			if it.where == fmt.Sprintf("e%d", w) {
				s[slot] = i
			}
		}
	}
	if s[sMain] < 0 || !o.legal(s) {
		return s, false
	}
	for _, w := range o.weapons() {
		if w == [2]int{s[sMain], s[sOff]} {
			return s, true
		}
	}
	return s, false
}

func (o *optimizer) swaps(s set) []set {
	var out []set
	others := 0
	for _, w := range o.weapons() {
		t := s
		t[sMain], t[sOff] = w[0], w[1]
		oneHand := (w[0] == s[sMain]) != (w[1] == s[sOff])
		if t == s || !o.legal(t) || (!oneHand && others >= 8) {
			continue
		}
		if !oneHand {
			others++
		}
		out = append(out, t)
	}
	for slot := range s {
		if slot == sMain || slot == sOff {
			continue
		}
		for _, i := range o.options(slot) {
			if i == s[slot] {
				continue
			}
			t := s
			t[slot] = i
			// An item worn in the other slot of its pair changes places.
			for other := range t {
				if other != slot && t[other] == i {
					t[other] = s[slot]
				}
			}
			if o.legal(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// Sets that wear more pieces of an armor set the character owns two or more of.
func (o *optimizer) setBonusSeeds(s set) []set {
	pieces := map[int][][2]int{}
	for slot := range s {
		for _, i := range o.options(slot) {
			if id := o.info(i).SetId; id != 0 {
				dup := false
				for _, p := range pieces[id] {
					dup = dup || p[0] == slot
				}
				if !dup {
					pieces[id] = append(pieces[id], [2]int{slot, i})
				}
			}
		}
	}
	var ids []int
	for id, p := range pieces {
		if len(p) >= 2 {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	var out []set
	for _, id := range ids {
		p := pieces[id]
		if len(p) > 6 {
			p = p[:6]
		}
		for mask := 1; mask < 1<<len(p); mask++ {
			t, n := s, 0
			for b, x := range p {
				if mask&(1<<b) != 0 {
					t[x[0]] = x[1]
					n++
				}
			}
			if n >= 2 && o.legal(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// The published sets as far as they are owned, the rest as in s: whole sets no chain of single swaps may reach.
func (o *optimizer) listSeeds(s set) []set {
	var out []set
	for _, l := range o.p.Lists {
		t, items := s, l.owned()
		for slot := range t {
			for _, want := range items {
				for _, i := range o.options(slot) {
					u := t
					u[slot] = i
					if o.pool[i].id == want.id && t[slot] != i && !o.listed(t, slot, items) && o.legal(u) {
						t = u
					}
				}
			}
		}
		// A two-hander and an off hand never go together.
		if t[sMain] >= 0 && t[sOff] >= 0 && o.info(t[sMain]).HandType == int(pb.HandType_HandTypeTwoHand) {
			t[sMain], t[sOff] = s[sMain], s[sOff]
		}
		if o.legal(t) {
			out = append(out, t)
		}
	}
	return out
}

func (o *optimizer) listed(s set, slot int, l []ownedItem) bool {
	for _, w := range l {
		if s[slot] >= 0 && o.pool[s[slot]].id == w.id {
			return true
		}
	}
	return false
}

func (o *optimizer) unique(sets []set, not set) []set {
	seen := map[string]bool{o.identity(not): true}
	var out []set
	for _, s := range sets {
		if k := o.identity(s); !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	return out
}

func (o *optimizer) health(s set) (float64, error) {
	k := o.identity(s)
	if v, ok := o.hp[k]; ok {
		return v, nil
	}
	v, err := o.sim.health(o.base, o.spec(s))
	if err == nil {
		o.hp[k] = v
	}
	return v, err
}

type absolute struct{ dps, threat, taken, health float64 }

// Sims sets against the baseline for the profile's goal.
func (o *optimizer) judge(baseline set, sets []set, precision float64, all bool) (absolute, []verdict, error) {
	var abs absolute
	out := make([]verdict, len(sets))
	if o.p.Goal == goalEstimate {
		sum := func(s set) float64 {
			v := 0.0
			for slot, i := range s {
				if i >= 0 {
					v += o.rough(i, slot)
				}
			}
			return v
		}
		b := sum(baseline)
		for i, s := range sets {
			if b > 0 {
				out[i].score = 100 * (sum(s)/b - 1)
			}
		}
		return abs, out, nil
	}
	req := proto.Clone(o.base).(*pb.RaidSimRequest)
	req.Raid.Parties[0].Players[0].Equipment = o.spec(baseline)
	specs := make([]*pb.EquipmentSpec, len(sets))
	for i, s := range sets {
		specs[i] = o.spec(s)
	}
	if o.fast {
		precision *= 2
	}
	run := func(m pb.PrecisionMetric) (float64, []measured, error) {
		b, r, err := o.sim.rank(req, specs, m, precision)
		return b.avg, r, err
	}
	if o.p.Goal == goalDPS {
		b, r, err := run(pb.PrecisionMetric_PrecisionMetricDps)
		if err != nil {
			return abs, nil, err
		}
		abs.dps = b
		for i, x := range r {
			out[i] = verdict{score: x.diff, err: x.err, dps: x.diff}
		}
		return abs, out, nil
	}
	threatErr, takenErr := make([]float64, len(sets)), make([]float64, len(sets))
	if all || o.p.Goal != goalSurvival {
		b, r, err := run(pb.PrecisionMetric_PrecisionMetricTps)
		if err != nil {
			return abs, nil, err
		}
		abs.threat = b
		for i, x := range r {
			out[i].threat, threatErr[i] = x.diff, x.err
		}
	}
	if all || o.p.Goal != goalThreat {
		b, r, err := run(pb.PrecisionMetric_PrecisionMetricDtps)
		if err != nil {
			return abs, nil, err
		}
		abs.taken = b
		if abs.health, err = o.health(baseline); err != nil {
			return abs, nil, err
		}
		for i, x := range r {
			hp, err := o.health(sets[i])
			if err != nil {
				return abs, nil, err
			}
			out[i].taken, takenErr[i], out[i].health = x.diff, x.err, 100*(hp/abs.health-1)
		}
	}
	for i := range out {
		v := &out[i]
		// How long the health lasts against the damage taken.
		survival := 100 * ((1+v.health/100)/(1+v.taken/100) - 1)
		switch o.p.Goal {
		case goalThreat:
			v.score, v.err = v.threat, threatErr[i]
		case goalSurvival:
			v.score, v.err = survival, takenErr[i]
		case goalBalanced:
			v.score, v.err = (v.threat+survival)/2, math.Hypot(threatErr[i], takenErr[i])/2
		}
	}
	return abs, out, nil
}

const clearBy = 0.1 // percent a swap has to win at least

func better(v verdict) bool { return v.score > math.Max(clearBy, 2*v.err) }

func changedSlots(a, b set) []int {
	var out []int
	for i := range a {
		if a[i] != b[i] {
			out = append(out, i)
		}
	}
	return out
}

// The best of the candidates and of their combination.
func (o *optimizer) step(cur set, cands []set, precision float64) (set, bool, []verdict, error) {
	_, vs, err := o.judge(cur, cands, precision, false)
	if err != nil {
		return cur, false, nil, err
	}
	var win []int
	for i, v := range vs {
		if better(v) {
			win = append(win, i)
		}
	}
	if len(win) == 0 {
		return cur, false, vs, nil
	}
	sort.Slice(win, func(a, b int) bool { return vs[win[a]].score > vs[win[b]].score })
	top := cands[win[0]]
	next := []set{top}
	combined, touched := top, map[int]bool{}
	for _, s := range changedSlots(cur, top) {
		touched[s] = true
	}
	for _, w := range win[1:] {
		ch := changedSlots(cur, cands[w])
		clash := false
		for _, s := range ch {
			clash = clash || touched[s]
		}
		if clash {
			continue
		}
		t := combined
		for _, s := range ch {
			t[s] = cands[w][s]
		}
		if !o.legal(t) {
			continue
		}
		combined = t
		for _, s := range ch {
			touched[s] = true
		}
		next = append(next, combined)
	}
	if len(next) == 1 {
		return top, true, vs, nil
	}
	_, nv, err := o.judge(cur, next, precision, false)
	if err != nil {
		return cur, false, nil, err
	}
	best := 0
	for i, v := range nv {
		if v.score > nv[best].score {
			best = i
		}
	}
	return next[best], true, vs, nil
}

type upgrade struct {
	id, enchant int32
	slot        int
	gain        float64
	source      string
	lists       []string
}

type close_ struct {
	slot int
	item ownedItem
	diff float64
}

type outcome struct {
	p           *profile
	ownTalents  bool
	talents     string
	best        set
	pool        []ownedItem
	abs         absolute
	worn        *verdict // the worn set against the best one
	estimated   bool
	seconds     float64
	alts        []close_
	upgrades    []upgrade
	fight       string // which fight this is: raid, boss, pack
	setUpgrades []setUpgrade
	scenes      map[string]*outcome // the same spec in a dungeon
	missing     map[string][2]int   // list name: owned, total
	err         string
}

func (o *optimizer) run() (*outcome, error) {
	res := &outcome{p: o.p, missing: map[string][2]int{}}
	cur := o.startSet()
	if o.from != nil {
		cur = *o.from
	}
	if cur[sMain] < 0 {
		return nil, fmt.Errorf("keine passenden Waffen in Taschen oder Bank")
	}
	if o.char.class == "WARRIOR" && o.p.hand("shield") && cur[sOff] < 0 {
		return nil, fmt.Errorf("kein Schild in Taschen oder Bank")
	}
	if o.p.Goal != goalEstimate && o.p.Request != "" && o.p.hand("dual") && len(o.p.Hands) == 1 && cur[sOff] < 0 {
		return nil, fmt.Errorf("keine zweite Waffe in Taschen oder Bank")
	}
	worn, wornOK := o.wornSet()
	var last []verdict
	var lastCands []set
	for round := 1; round <= 6; round++ {
		cands := o.swaps(cur)
		if round == 1 && wornOK {
			cands = append(cands, worn)
		}
		if round == 1 {
			cands = append(cands, o.listSeeds(cur)...)
		}
		if round <= 2 {
			cands = append(cands, o.setBonusSeeds(cur)...)
		}
		cands = o.unique(cands, cur)
		if len(cands) == 0 {
			break
		}
		o.log("  Runde %d: %d Varianten", round, len(cands))
		precision := 0.5
		if round > 1 {
			precision = 0.3
		}
		next, moved, vs, err := o.step(cur, cands, precision)
		if err != nil {
			return nil, err
		}
		last, lastCands = vs, cands
		if !moved {
			break
		}
		cur = next
	}
	res.best = cur
	// Near ties of the last round, for the window.
	for i, v := range last {
		if ch := changedSlots(cur, lastCands[i]); len(ch) == 1 && v.score > -0.5 && (v.score != 0 || o.p.Goal != goalEstimate) && lastCands[i][ch[0]] >= 0 {
			res.alts = append(res.alts, close_{ch[0], o.pool[lastCands[i][ch[0]]], v.score})
		}
	}
	sort.Slice(res.alts, func(a, b int) bool { return res.alts[a].diff > res.alts[b].diff })

	compare := []set{cur}
	if wornOK && o.identity(worn) != o.identity(cur) {
		compare[0] = worn
	}
	abs, vs, err := o.judge(cur, compare, 0.3, true)
	if err != nil {
		return nil, err
	}
	res.abs = abs
	if wornOK {
		res.worn = &vs[0]
	}
	if err := o.findUpgrades(cur, res); err != nil {
		return nil, err
	}
	if err := o.findSetUpgrades(cur, res); err != nil {
		return nil, err
	}
	res.pool = o.pool
	return res, nil
}

// Every item of the lists the character does not own, put on the best set with the enchant that is there now.
func (o *optimizer) findUpgrades(cur set, res *outcome) error {
	have := map[int32]bool{}
	for _, it := range o.pool[:o.owned] {
		have[it.id] = true
	}
	index := map[int32]int{}
	var want []upgrade
	for _, l := range o.p.Lists {
		n := [2]int{}
		for _, it := range l.owned() {
			if it.id == 0 || o.db.items[it.id] == nil {
				continue
			}
			n[1]++
			if have[it.id] {
				n[0]++
				continue
			}
			if i, ok := index[it.id]; ok {
				if u := &want[i]; u.lists[len(u.lists)-1] != l.Name {
					u.lists = append(u.lists, l.Name)
				}
				continue
			}
			index[it.id] = len(want)
			want = append(want, upgrade{id: it.id, enchant: it.enchant, lists: []string{l.Name}, source: o.db.items[it.id].sourceText(o.db), gain: math.Inf(-1)})
		}
		res.missing[l.Name] = n
	}
	var sets []set
	var of, slots []int
	for w := range want {
		for slot := range cur {
			o.pool = append(o.pool, ownedItem{id: want[w].id, where: "x"})
			i := len(o.pool) - 1
			if !o.fits(i, slot) || !o.db.items[want[w].id].usable(rules[o.char.class], o.char.level) {
				o.pool = o.pool[:i]
				continue
			}
			if cur[slot] >= 0 && o.enchantFits(o.pool[cur[slot]].enchant, i) {
				o.pool[i].enchant = o.pool[cur[slot]].enchant
			}
			t := cur
			t[slot] = i
			two := func(i int) bool { return i >= 0 && o.info(i).HandType == int(pb.HandType_HandTypeTwoHand) }
			if slot == sMain && two(i) {
				t[sOff] = -1
			}
			// A one-hander or off hand alone is no fair rival to a worn two-hander.
			if (slot == sOff && two(cur[sMain])) || (slot == sMain && !two(i) && two(cur[sMain])) || !o.legal(t) {
				o.pool = o.pool[:i]
				continue
			}
			sets, of, slots = append(sets, t), append(of, w), append(slots, slot)
		}
	}
	if len(sets) == 0 {
		return nil
	}
	if err := o.fillDatabase(); err != nil {
		return err
	}
	o.log("  %d Items aus den Listen fehlen dir, simuliere sie", len(want))
	_, vs, err := o.judge(cur, sets, 0.5, false)
	if err != nil {
		return err
	}
	for i, v := range vs {
		u := &want[of[i]]
		if better(v) && v.score > u.gain {
			u.gain, u.slot = v.score, slots[i]
		}
	}
	for _, u := range want {
		if !math.IsInf(u.gain, -1) {
			res.upgrades = append(res.upgrades, u)
		}
	}
	sort.Slice(res.upgrades, func(a, b int) bool { return res.upgrades[a].gain > res.upgrades[b].gain })
	return nil
}

// Whether an enchant can go on the item: same kind of item, and for weapons the same kind of enchant.
func (o *optimizer) enchantFits(enchant int32, i int) bool {
	it := o.info(i)
	for _, r := range o.db.enchants[enchant] {
		var e struct {
			Type        int
			ExtraTypes  []int
			EnchantType int
		}
		if json.Unmarshal(r, &e) != nil {
			continue
		}
		ok := e.Type == it.Type
		for _, t := range e.ExtraTypes {
			ok = ok || t == it.Type
		}
		if !ok {
			continue
		}
		switch pb.EnchantType(e.EnchantType) {
		case pb.EnchantType_EnchantTypeTwoHand:
			ok = it.HandType == int(pb.HandType_HandTypeTwoHand)
		case pb.EnchantType_EnchantTypeShield:
			ok = it.WeaponType == int(pb.WeaponType_WeaponTypeShield)
		case pb.EnchantType_EnchantTypeNormal:
			ok = it.WeaponType != int(pb.WeaponType_WeaponTypeShield)
		}
		if ok {
			return true
		}
	}
	return false
}

func (o *optimizer) fillDatabase() error {
	if o.base == nil {
		return nil
	}
	return o.db.addTo(o.base.Raid.Parties[0].Players[0].Database, o.pool)
}
