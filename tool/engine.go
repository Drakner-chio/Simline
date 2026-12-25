package main

// Loads the running sim's data and works out the sets of a character. Used by the program on the player's computer
// and by the server alike.

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	pb "simline/proto"

	"google.golang.org/protobuf/proto"
)

//go:embed embed
var files embed.FS

type engine struct {
	cmds     []*exec.Cmd
	sims     []*simClient // each works on a spec of its own
	db       *database
	version  string
	lists    map[string][]byte // the wowsims preset files, by our file name
	profiles []*profile
	requests map[string]json.RawMessage
}

// Starts the sim installed in dir, count times on separate cores, and reads what it knows. One sim gains little from
// many cores, several beside each other do.
func startEngine(dir string, port, count int) (*engine, error) {
	e := &engine{}
	groups := []cpuSet(nil)
	if count > 1 {
		if groups = cpuGroups(count); groups == nil {
			count = 1
		}
	}
	for i := 0; i < count; i++ {
		var g *cpuSet
		if groups != nil {
			g = &groups[i]
		}
		cmd, sim, version, err := startSim(dir, port+i, g)
		if err != nil {
			e.stop()
			return nil, err
		}
		e.cmds, e.sims, e.version = append(e.cmds, cmd), append(e.sims, sim), version
	}
	if err := e.load(dir); err != nil {
		e.stop()
		return nil, err
	}
	return e, nil
}

func (a *engine) load(dir string) error {
	data, err := a.sims[0].get("/forever/assets/database/db.json")
	if err != nil {
		return err
	}
	if a.db, err = loadDatabase(data); err != nil {
		return err
	}
	a.lists = loadLists(dir, a.version)
	if a.profiles, a.requests, err = loadProfiles(); err != nil {
		return err
	}
	return a.useLive()
}

func (a *engine) stop() {
	for _, c := range a.cmds {
		c.Process.Kill()
		c.Wait()
	}
}

func (a *engine) alive() bool {
	for _, s := range a.sims {
		if _, err := s.get("/version"); err != nil {
			return false
		}
	}
	return true
}

type options struct {
	Fast     bool `json:"fast"`
	act      *activity
	OwnOnly  bool     `json:"ownOnly"`
	Profiles []string `json:"profiles"`
}

func (o options) wants(key string) bool {
	if len(o.Profiles) == 0 {
		return true
	}
	for _, p := range o.Profiles {
		if p == key {
			return true
		}
	}
	return false
}

// Preset gear and rotations of exactly the sim's version from GitHub, kept on disk, with the built-in copies as fallback.
func loadLists(dir, version string) map[string][]byte {
	out := map[string][]byte{}
	cache := filepath.Join(dir, "listen", version)
	entries, _ := files.ReadDir("embed/lists")
	fresh, offline := 0, false
	for _, e := range entries {
		n := e.Name()
		data, err := os.ReadFile(filepath.Join(cache, n))
		if err != nil && !offline && strings.HasPrefix(version, "v") {
			data, err = fetch("https://raw.githubusercontent.com/wowsims/forever/"+version+"/ui/specs/warrior/"+repoPath(n), 15*time.Second)
			if err == nil && json.Valid(data) {
				fresh++
				writeFile(filepath.Join(cache, n), string(data))
			} else {
				offline = err != nil && !strings.Contains(err.Error(), "404")
			}
		}
		if err != nil || !json.Valid(data) {
			data, _ = files.ReadFile("embed/lists/" + n)
		}
		out[n] = data
	}
	if fresh > 0 {
		fmt.Printf("%d aktuelle Listen und Rotationen geladen.\n", fresh)
	}
	return out
}

func repoPath(n string) string {
	spec, rest := "dps", strings.TrimPrefix(n, "dps_")
	if strings.HasPrefix(n, "protection_") {
		spec, rest = "protection", strings.TrimPrefix(n, "protection_")
	}
	for _, d := range []string{"gear_sets", "apls"} {
		if f, ok := strings.CutPrefix(rest, d+"_"); ok {
			return spec + "/" + d + "/" + f
		}
	}
	return spec + "/" + rest
}

// Puts the lists and rotations just read from GitHub in place of the built-in ones.
func (a *engine) useLive() error {
	for _, p := range a.profiles {
		if p.Cls != "WARRIOR" {
			continue
		}
		for i := range p.Lists {
			f := liveLists[liveKey(p)][p.Lists[i].Name]
			if f == "" {
				continue
			}
			var g struct {
				Items []*struct{ Id, Enchant, RandomSuffix int32 }
			}
			if err := json.Unmarshal(a.lists[f], &g); err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			var items [][3]int32
			for _, x := range g.Items {
				if x != nil && x.Id != 0 {
					items = append(items, [3]int32{x.Id, x.Enchant, x.RandomSuffix})
				}
			}
			if len(items) > 0 {
				p.Lists[i].Items = items
			}
		}
	}
	return nil
}

func (a *engine) request(c *character, x plan) (*pb.RaidSimRequest, error) {
	req := &pb.RaidSimRequest{}
	if err := lenient.Unmarshal(a.requests[x.p.Request], req); err != nil {
		return nil, err
	}
	pl := req.Raid.Parties[0].Players[0]
	if f := liveRotations[liveKey(x.p)]; f != "" && c.class == "WARRIOR" {
		rot := &pb.APLRotation{}
		if err := lenient.Unmarshal(a.lists[f], rot); err != nil {
			return nil, fmt.Errorf("Rotation: %w", err)
		}
		pl.Rotation = rot
	}
	pl.TalentsString = x.talents
	if r, ok := pb.Race_value["Race"+c.race]; ok && r != 0 {
		pl.Race = pb.Race(r)
	}
	pl.Profession1, pl.Profession2 = 0, 0
	for i, n := range c.professions {
		v := pb.Profession(pb.Profession_value[n])
		if i == 0 {
			pl.Profession1 = v
		} else if i == 1 {
			pl.Profession2 = v
		}
	}
	return req, nil
}

type logger func(format string, v ...any)

// Works out every wanted spec. step is called after each, so half a result can already be shown.
func (a *engine) runCharacter(c *character, opt options, log logger, step func(*charResult)) (*charResult, error) {
	r := &charResult{char: c, at: time.Now()}
	rule, ok := rules[c.class]
	if !ok {
		return nil, fmt.Errorf("Klasse %s kenne ich nicht", c.class)
	}
	var pool []ownedItem
	seen := map[int32]bool{}
	for _, it := range c.items {
		info := a.db.items[it.id]
		if info == nil {
			if !seen[it.id] {
				seen[it.id] = true
				r.unknown = append(r.unknown, it.id)
			}
			continue
		}
		if info.usable(rule, c.level) {
			pool = append(pool, it)
		}
	}
	bank := ""
	if !c.bankSeen {
		bank = " (Bank noch nicht gesehen, einmal öffnen)"
	}
	log("%d brauchbare Teile%s", len(pool), bank)
	if c.level < simLevel {
		log("Stufe %d: WoWSims rechnet nur mit %d, darum nach Stat-Gewichten geschätzt.", c.level, simLevel)
	}
	if len(opt.Profiles) == 0 {
		opt.Profiles = c.specs
	}
	var plans []plan
	for _, x := range plansFor(a.profiles, c) {
		// One estimate per tank spec: the weights know no goals.
		if c.level < simLevel && (x.p.Goal == goalSurvival || x.p.Goal == goalThreat) {
			continue
		}
		if opt.wants(x.p.Key) && (x.own || !opt.OwnOnly || len(c.talents) == 0) {
			plans = append(plans, x)
		}
	}
	if len(plans) == 0 {
		return nil, errors.New("keine der gewählten Skillungen passt zu diesem Charakter")
	}
	r.total = len(plans)
	opt.act.plan(plans, c)
	for i := range plans {
		plans[i].watch = func(fight, state string) { opt.act.set(i, fight, state) }
	}
	step(r)
	// Several specs at once, shown in the order of the plans.
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		next  int
		crash error
		found = make([]*outcome, len(plans))
	)
	for _, sim := range a.sims {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				i := next
				next++
				stop := crash != nil || i >= len(plans)
				mu.Unlock()
				if stop {
					return
				}
				res, err := a.runPlan(sim, c, plans[i], pool, opt.Fast, log)
				opt.act.close(i)
				mu.Lock()
				if err != nil {
					crash = err
				} else {
					found[i], r.done = res, nil
					for _, o := range found {
						if o != nil {
							r.done = append(r.done, o)
						}
					}
					step(r)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return r, crash
}

// One spec. An error here means the sim is gone; a spec that cannot be worked out is a result with a reason.
func (a *engine) runPlan(sim *simClient, c *character, x plan, pool []ownedItem, fast bool, log logger) (res *outcome, err error) {
	defer func() {
		// A character nobody thought of must not take the server down.
		if p := recover(); p != nil {
			err = fmt.Errorf("interner Fehler: %v", p)
		}
	}()
	p, start := x.p, time.Now()
	say := log
	if len(a.sims) > 1 {
		say = func(f string, v ...any) { log("%s: %s", p.Name, strings.TrimSpace(fmt.Sprintf(f, v...))) }
	} else {
		log("%s", p.Name)
	}
	res, bad := a.runProfile(sim, c, x, append([]ownedItem(nil), pool...), fast, say)
	if bad != nil {
		if _, gone := sim.get("/version"); gone != nil {
			return nil, fmt.Errorf("die Sim ist abgestürzt: %w", bad)
		}
		say("  übersprungen: %s", bad)
		return &outcome{p: p, err: bad.Error()}, nil
	}
	res.seconds = time.Since(start).Seconds()
	line := fmt.Sprintf("  fertig nach %.0f s", res.seconds)
	if res.worn != nil {
		line += fmt.Sprintf(", angelegtes Set liegt %.1f %% dahinter", -res.worn.score)
	}
	say("%s", line)
	return res, nil
}

const simLevel = 60

func (a *engine) runProfile(sim *simClient, c *character, x plan, pool []ownedItem, fast bool, log logger) (*outcome, error) {
	p := x.p
	if c.level < simLevel && p.Goal != goalEstimate {
		q := *p
		q.Goal, q.Lists = goalEstimate, nil
		p = &q
	}
	// One fight, starting from a set that is good already, if there is one.
	fight := func(key string, p *profile, base *pb.RaidSimRequest, from *set) (*outcome, error) {
		x.watch(key, "running")
		o := &optimizer{sim: sim, db: a.db, char: c, p: p, pool: append([]ownedItem(nil), pool...), owned: len(pool), hp: map[string]float64{},
			scores: map[[2]int]float64{}, opts: map[int][]int{}, fast: fast, log: log, base: base, from: from}
		if err := o.fillDatabase(); err != nil {
			return nil, err
		}
		out, err := o.run()
		if err == nil {
			x.watch(key, "done")
			out.ownTalents, out.talents, out.estimated = x.own, x.talents, p.Goal == goalEstimate
		}
		return out, err
	}
	if p.Goal == goalEstimate { // knows no fights
		return fight("", p, nil, nil)
	}
	raid, err := a.request(c, x)
	if err != nil {
		return nil, err
	}
	preset := proto.Clone(raid).(*pb.RaidSimRequest)
	// The first fight wanted is the result itself, the others hang on it.
	var res *outcome
	fights := c.fightsFor(p)
	if slices.Contains(fights, "raid") {
		if c.raidBuffs != nil {
			applyBuffs(raid, c.raidBuffs, false)
		}
		if res, err = fight("raid", p, raid, nil); err != nil {
			return nil, err
		}
		res.fight = "raid"
	}
	for _, s := range dungeon {
		if !slices.Contains(fights, s.Key) {
			continue
		}
		log("  %s", s.Key)
		var from *set
		if res != nil {
			from = &res.best
		}
		out, err := fight(s.Key, s.profile(p), s.apply(preset, c.class, c.groupBuffs), from)
		if err != nil {
			return nil, err
		}
		if res == nil {
			res, out.fight = out, s.Key
			continue
		}
		// Four targets and less damage than on one: this rotation knows no area damage, so the set would mean nothing.
		b := res.scenes["boss"]
		if res.fight == "boss" {
			b = res
		}
		if s.targets > 1 && b != nil && p.Goal == goalDPS && out.abs.dps <= b.abs.dps {
			log("  %s: die Rotation kennt keinen Flächenschaden", s.Key)
			continue
		}
		if res.scenes == nil {
			res.scenes = map[string]*outcome{}
		}
		res.scenes[s.Key] = out
	}
	if res == nil {
		return nil, errors.New("kein Kampf gewählt")
	}
	return res, nil
}
