package main

// The fights besides the raid boss: what a group of five meets in a dungeon.

import (
	"strings"

	pb "simline/proto"

	"google.golang.org/protobuf/proto"
)

type scene struct {
	Key                 string
	duration, variation float64
	targets             int
	level               int32
	armor               float64
	damage              float64 // of one target, against that of the raid boss
}

var dungeon = []*scene{
	{Key: "boss", duration: 60, variation: 10, targets: 1, level: 62, armor: 3400, damage: 0.4},
	{Key: "pack", duration: 30, variation: 5, targets: 4, level: 61, armor: 3000, damage: 0.2},
}

// The spec in this scene. Raid drops are no use to somebody who runs dungeons, so only the lists from before the
// raids count, where a spec has such lists.
func (s *scene) profile(p *profile) *profile {
	q := *p
	q.Lists, q.noRaid = nil, true
	for _, l := range p.Lists {
		if strings.HasPrefix(l.Name, "Pre") {
			q.Lists = append(q.Lists, l)
		}
	}
	if q.Lists == nil {
		q.Lists = p.Lists
	}
	return &q
}

// Turns the raid boss into the scene: other targets, and only the buffs the player ticked for dungeons.
func (s *scene) apply(raid *pb.RaidSimRequest, class string, ticked []string) *pb.RaidSimRequest {
	r := proto.Clone(raid).(*pb.RaidSimRequest)
	e := r.Encounter
	e.Duration, e.DurationVariation = s.duration, s.variation
	t := e.Targets[0]
	t.Level, t.CanCrush = s.level, false
	t.MinBaseDamage *= s.damage
	t.Stats[pb.Stat_StatArmor] = s.armor
	for len(e.Targets) < s.targets {
		e.Targets = append(e.Targets, proto.Clone(t).(*pb.Target))
	}
	if ticked == nil {
		ticked = usualBuffs(class)
	}
	applyBuffs(r, ticked, true)
	return r
}
