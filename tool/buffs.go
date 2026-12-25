package main

// The buffs a player can tick, each with what it switches in the sim. addon/Simline/Buffs.lua has the same keys.

import (
	"slices"

	pb "simline/proto"
)

type support struct {
	raid  *pb.RaidBuffs
	party *pb.PartyBuffs
	own   *pb.IndividualBuffs
	enemy *pb.Debuffs
	food  *pb.ConsumesSpec
}

type buff struct {
	key    string
	single bool // a debuff somebody keeps on one enemy: not on a whole pack
	set    func(s *support, on bool)
}

// A value the preset has already stays: it may be an improved one.
func rank[T ~int32](v *T, on bool) {
	if !on {
		*v = 0
	} else if *v == 0 {
		*v = 1
	}
}

var buffs = []buff{
	{"fort", false, func(s *support, on bool) { s.raid.PowerWordFortitude = on }},
	{"spirit", false, func(s *support, on bool) { s.raid.PrayerOfSpirit = on }},
	{"motw", false, func(s *support, on bool) { s.raid.MarkOfTheWild = on }},
	{"lotp", false, func(s *support, on bool) { s.raid.LeaderOfThePack = on }},
	{"moonkin", false, func(s *support, on bool) { s.raid.MoonkinAura = on }},
	{"faerie", true, func(s *support, on bool) { s.enemy.FaerieFire = on }},
	{"kings", false, func(s *support, on bool) { s.own.GreaterBlessingOfKings = on }},
	{"might", false, func(s *support, on bool) { rank(&s.own.GreaterBlessingOfMight, on) }},
	{"wisdom", false, func(s *support, on bool) { rank(&s.own.GreaterBlessingOfWisdom, on) }},
	{"jow", true, func(s *support, on bool) { s.enemy.JudgementOfWisdom = on }},
	{"soe", false, func(s *support, on bool) { rank(&s.raid.StrengthOfEarthTotem, on) }},
	{"goa", false, func(s *support, on bool) { rank(&s.raid.GraceOfAirTotem, on) }},
	{"wf", false, func(s *support, on bool) { s.raid.WindfuryTotem = on }},
	{"mana", false, func(s *support, on bool) { rank(&s.party.ManaSpringTotem, on) }},
	{"shout", false, func(s *support, on bool) { rank(&s.raid.BattleShout, on) }},
	{"sunder", true, func(s *support, on bool) { s.enemy.SunderArmor = on }},
	{"demo", false, func(s *support, on bool) { s.enemy.DemoralizingShout = on }},
	{"ai", false, func(s *support, on bool) { s.raid.ArcaneIntellect = on }},
	{"coe", true, func(s *support, on bool) { s.enemy.CurseOfElements = on }},
	{"cor", true, func(s *support, on bool) { s.enemy.CurseOfRecklessness = on }},
	{"pact", false, func(s *support, on bool) { s.party.BloodPact = on }},
	{"trueshot", false, func(s *support, on bool) { s.raid.TrueshotAura = on }},
	{"mark", true, func(s *support, on bool) { s.enemy.HuntersMark = on }},
	{"expose", true, func(s *support, on bool) { s.enemy.ExposeArmor = on }},
	// Consumables come from the preset, a tick only keeps them.
	{"food", false, func(s *support, on bool) {
		if !on {
			s.food.FoodId = 0
		}
	}},
	{"oil", false, func(s *support, on bool) {
		if !on {
			s.food.MhImbueId, s.food.OhImbueId, s.food.SwapMhImbueId, s.food.SwapOhImbueId = 0, 0, 0, 0
		}
	}},
	{"flask", false, func(s *support, on bool) {
		if !on {
			s.food.FlaskId = 0
		}
	}},
	{"elixir", false, func(s *support, on bool) {
		if !on {
			s.food.ElixirIds, s.food.ExtraIds = nil, nil
		}
	}},
	{"potion", false, func(s *support, on bool) {
		if !on {
			c := s.food
			c.Potions, c.ConjuredItems = nil, nil
			c.ConjuredId, c.ExplosiveId, c.ResourcePotId, c.DefensivePotId, c.OffensivePotId = 0, 0, 0, 0, 0
		}
	}},
}

// Sets the ticked buffs and clears the others. In a dungeon (alone) whatever else the preset brings goes, too.
func applyBuffs(r *pb.RaidSimRequest, ticked []string, alone bool) {
	party := r.Raid.Parties[0]
	pl := party.Players[0]
	s := &support{r.Raid.Buffs, party.Buffs, pl.Buffs, r.Raid.Debuffs, pl.Consumables}
	if alone || s.raid == nil {
		s.raid = &pb.RaidBuffs{}
	}
	if alone || s.party == nil {
		s.party = &pb.PartyBuffs{}
	}
	if alone || s.own == nil {
		s.own = &pb.IndividualBuffs{}
	}
	if alone || s.enemy == nil {
		s.enemy = &pb.Debuffs{}
	}
	if s.food == nil {
		s.food = &pb.ConsumesSpec{}
	}
	for _, b := range buffs {
		b.set(s, slices.Contains(ticked, b.key) && !(b.single && len(r.Encounter.Targets) > 1))
	}
	r.Raid.Buffs, party.Buffs, pl.Buffs, r.Raid.Debuffs, pl.Consumables = s.raid, s.party, s.own, s.enemy, s.food
}

// What a group of five brings when nobody ticked anything.
func usualBuffs(class string) []string {
	out := []string{"fort", "food", "oil"}
	if class != "WARRIOR" {
		out = append(out, "sunder")
	}
	return append(out, map[string][]string{
		"PALADIN": {"kings"}, "SHAMAN": {"soe", "wf"}, "DRUID": {"motw", "faerie"}, "MAGE": {"ai"}, "PRIEST": {"spirit"},
	}[class]...)
}
