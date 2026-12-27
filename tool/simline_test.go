package main

import (
	"errors"
	"fmt"
	"google.golang.org/protobuf/proto"
	"os"
	pb "simline/proto"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const export = "SIMLINE1;key=Testo Sterone-Forever;name=Testo;class=WARRIOR;race=Orc;level=60;prof=Mining;active=3;tal.3=04-05050005-050530120301021351;bank=1;t=1;items=18466:0:0:e13,12784:0:0:b,1639:0:12720:k"

func TestAnonymousKeepsEverythingButTheName(t *testing.T) {
	c := parseExport(export)
	a := parseExport(c.anonymous())
	if strings.Contains(c.anonymous(), "Testo") {
		t.Fatal("name goes out:", c.anonymous())
	}
	if a.owned != c.owned || len(a.items) != 3 || a.talents[3] != c.talents[3] || a.class != c.class || !a.bankSeen {
		t.Fatalf("lost something: %+v", a)
	}
}

func TestMovingItemsIsNoReasonToSimAgain(t *testing.T) {
	a, b := parseExport(export), parseExport(strings.Replace(export, "12784:0:0:b", "12784:0:0:e16", 1))
	if a.signature != b.signature {
		t.Fatal("signature depends on where an item is")
	}
}

func TestOwnTalentsGoToTheClosestBuildFirst(t *testing.T) {
	all, _, err := loadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	c := &character{class: "WARRIOR", talents: map[int]string{2: "30303213032-050500350122110231"}}
	p := plansFor(all, c)
	if len(p) != 6 || p[0].p.Key != "fury2h" || !p[0].own || p[1].own {
		t.Fatalf("got %d plans, first %s", len(p), p[0].p.Key)
	}
	for class := range rules {
		if len(plansFor(all, &character{class: class})) == 0 {
			t.Error("no specs for", class)
		}
	}
}

func TestExamplesAreValid(t *testing.T) {
	data, _ := files.ReadFile("embed/examples.json")
	var ex map[string]string
	if err := json.Unmarshal(data, &ex); err != nil || len(ex) != len(rules) {
		t.Fatal(err, len(ex))
	}
	for n, e := range ex {
		if c := parseExport(e); c == nil || len(c.items) < 10 {
			t.Error("bad example", n)
		}
	}
}

func post(s *server, body, token, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://box:3345/api/jobs", strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, r)
	return w
}

func TestServerTakesJobs(t *testing.T) {
	s := newServer(t.TempDir(), "secret")
	body, _ := json.Marshal(jobRequest{Export: export})
	if w := post(s, string(body), "", ""); w.Code != http.StatusUnauthorized {
		t.Error("without key:", w.Code)
	}
	if w := post(s, string(body), "secret", "http://evil.example"); w.Code != http.StatusForbidden {
		t.Error("from another site:", w.Code)
	}
	for _, bad := range []string{"", "{}", `{"export":"hello"}`, `{"export":"SIMLINE1;key=x;class=BARD;level=60;items=1:0:0:b"}`, `{"export":"SIMLINE1;key=x;class=WARRIOR;level=99;items=1:0:0:b"}`,
		`{"export":"SIMLINE1;key=x;class=WARRIOR;level=60;tal.1=abc;items=1:0:0:b"}`} {
		if w := post(s, bad, "secret", ""); w.Code != http.StatusBadRequest {
			t.Error("took", bad, w.Code)
		}
	}
	w := post(s, string(body), "secret", "http://box:3345")
	var first, second jobView
	json.Unmarshal(w.Body.Bytes(), &first)
	if w.Code != http.StatusAccepted || first.State != "waiting" || first.Position != 1 || strings.Contains(w.Body.String(), "Testo") {
		t.Fatal(w.Code, w.Body)
	}
	json.Unmarshal(post(s, string(body), "secret", "").Body.Bytes(), &second)
	if second.ID != first.ID || len(s.queue) != 1 {
		t.Error("the same job is queued twice")
	}
}

func TestFullQueue(t *testing.T) {
	s := newServer(t.TempDir(), "")
	for i := 0; i < maxWaiting; i++ {
		s.queue = append(s.queue, &job{})
	}
	body, _ := json.Marshal(jobRequest{Export: export})
	if w := post(s, string(body), "", ""); w.Code != http.StatusTooManyRequests {
		t.Error(w.Code)
	}
}

func TestSimCount(t *testing.T) {
	for _, x := range []struct {
		threads int
		asked   string
		want    int
	}{{24, "", 4}, {4, "", 1}, {40, "", 6}, {24, "2", 2}, {4, "9", 4}, {24, "x", 4}} {
		if got := simCount(x.threads, x.asked); got != x.want {
			t.Error(x, got)
		}
	}
}

func TestSourceFetchesAndSays(t *testing.T) {
	code := http.StatusNoContent
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/simline/worker/next" || r.Header.Get("Authorization") != "Bearer k" {
			t.Error(r.URL.Path, r.Header)
		}
		w.WriteHeader(code)
	}))
	defer site.Close()
	s := newSource(site.URL+"/", "k")
	if s.work(&engine{}, &activityLog{}) || s.state() != "" {
		t.Error("no job is no problem:", s.state())
	}
	code = http.StatusUnauthorized
	if s.work(&engine{}, &activityLog{}) || !strings.Contains(s.state(), "SIMLINE_SOURCE_KEY") {
		t.Error("wrong key:", s.state())
	}
	if newSource("", "k") != nil {
		t.Error("no address, no source")
	}
}

func TestRound(t *testing.T) {
	if round2(1.236) != 1.24 || round2(-1.236) != -1.24 || round2(0) != 0 {
		t.Error(round2(1.236), round2(-1.236))
	}
}

func TestSceneTurnsTheRaidIntoADungeon(t *testing.T) {
	profiles, requests, err := loadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range profiles {
		if p.Goal == goalEstimate {
			continue
		}
		raid := &pb.RaidSimRequest{}
		if err := lenient.Unmarshal(requests[p.Request], raid); err != nil {
			t.Fatal(p.Key, err)
		}
		for _, s := range dungeon {
			r := s.apply(raid, p.Cls, nil)
			pl := r.Raid.Parties[0].Players[0]
			if len(r.Encounter.Targets) != s.targets || r.Encounter.Duration != s.duration || pl.Consumables.GetFlaskId() != 0 || len(pl.Consumables.GetPotions()) != 0 {
				t.Error(p.Key, s.Key, "is still a raid")
			}
			if len(raid.Encounter.Targets) != 1 || raid.Encounter.Duration != 180 {
				t.Fatal(p.Key, "the raid itself was changed")
			}
			if q := s.profile(p); len(q.Lists) == 0 && len(p.Lists) > 0 {
				t.Error(p.Key, "lost its lists")
			}
		}
	}
}

// The addon shows every spec with a tick before anything was simmed, so it needs the same list.
func TestAddonKnowsTheSpecs(t *testing.T) {
	lua, err := os.ReadFile("../addon/Simline/Specs.lua")
	if err != nil {
		t.Skip("no addon here")
	}
	profiles, _, err := loadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range profiles {
		if !strings.Contains(string(lua), fmt.Sprintf("key = %q, name = %q", p.Key, p.Name)) {
			t.Error("Specs.lua lacks", p.Key, p.Name)
		}
	}
	if n := strings.Count(string(lua), "key ="); n != len(profiles) {
		t.Error("Specs.lua has", n, "specs, the program", len(profiles))
	}
}

func TestTicks(t *testing.T) {
	const s = "SIMLINE1;key=A-B;name=A;class=MAGE;race=Orc;level=60;prof=;n=5;want=fire,arcane;fights=pack;bank=1;items=1:0:0:b"
	c := parseExport(s)
	if c.ticked() != "fire,arcane|pack" || c.wantsFight("raid") || !c.wantsFight("pack") {
		t.Error(c.ticked())
	}
	if a := parseExport(c.anonymous()); a.ticked() != c.ticked() || a.signature != c.signature {
		t.Error("ticks get lost on the way:", c.anonymous())
	}
	if parseExport(strings.Replace(s, "n=5", "n=6", 1)).signature != c.signature {
		t.Error("another click is no other job")
	}
	if parseExport(strings.Replace(s, "fights=pack", "fights=raid", 1)).signature == c.signature {
		t.Error("another fight is another job")
	}
	if old := parseExport("SIMLINE1;key=A-B;class=MAGE;items="); old.ticked() != "" || !old.wantsFight("raid") {
		t.Error("an export without ticks means everything")
	}
}

func TestBuffTicks(t *testing.T) {
	profiles, requests, err := loadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, b := range buffs {
		all = append(all, b.key)
	}
	for _, p := range profiles {
		if p.Goal == goalEstimate {
			continue
		}
		raid := &pb.RaidSimRequest{}
		if err := lenient.Unmarshal(requests[p.Request], raid); err != nil {
			t.Fatal(err)
		}
		poison := raid.Raid.Parties[0].Players[0].Consumables.GetMhWeaponImbueId()
		boss := dungeon[0].apply(raid, p.Cls, []string{"wf", "sunder", "might", "flask"})
		pack := dungeon[1].apply(raid, p.Cls, []string{"wf", "sunder", "might", "flask"})
		none := dungeon[0].apply(raid, p.Cls, []string{"none"})
		pl := boss.Raid.Parties[0].Players[0]
		if !boss.Raid.Buffs.WindfuryTotem || boss.Raid.Buffs.PowerWordFortitude || !boss.Raid.Debuffs.SunderArmor || pl.Buffs.GreaterBlessingOfMight == 0 || pl.Buffs.GreaterBlessingOfKings {
			t.Error(p.Key, "ticks for the boss are not what is simmed")
		}
		if pack.Raid.Debuffs.SunderArmor || !pack.Raid.Buffs.WindfuryTotem {
			t.Error(p.Key, "one enemy's debuff is on the pack")
		}
		if c := pl.Consumables; c.FoodId != 0 || len(c.Potions) != 0 || c.MhWeaponImbueId != poison || c.FlaskId != raid.Raid.Parties[0].Players[0].Consumables.GetFlaskId() {
			t.Error(p.Key, "consumables", c)
		}
		if none.Raid.Buffs.PowerWordFortitude || none.Raid.Debuffs.SunderArmor {
			t.Error(p.Key, "none is not none")
		}
		full := proto.Clone(raid).(*pb.RaidSimRequest)
		applyBuffs(full, all, false)
		if !proto.Equal(full.Raid.Parties[0].Players[0].Consumables, raid.Raid.Parties[0].Players[0].Consumables) {
			t.Error(p.Key, "ticking everything changed the consumables")
		}
	}
	lua, err := os.ReadFile("../addon/Simline/Buffs.lua")
	if err != nil {
		t.Skip("no addon here")
	}
	for _, k := range all {
		if !strings.Contains(string(lua), fmt.Sprintf("key = %q", k)) {
			t.Error("Buffs.lua lacks", k)
		}
	}
	if n := strings.Count(string(lua), "key = "); n != len(all) {
		t.Error("Buffs.lua has", n, "buffs, the program", len(all))
	}
	c := parseExport("SIMLINE1;key=A-B;class=MAGE;race=Orc;level=60;prof=;want=fire;fights=boss;db=fort,ai;items=1:0:0:b")
	if a := parseExport(c.anonymous()); c.ticked() != "fire|boss||fort,ai" || a.ticked() != c.ticked() || a.signature != c.signature || a.raidBuffs != nil {
		t.Error("buffs get lost on the way:", c.ticked(), c.anonymous())
	}
}

func TestReachable(t *testing.T) {
	pvp := func(f int) *itemInfo { return &itemInfo{Sources: []itemSource{{Pvp: &struct{ Faction int }{f}}}} }
	if !pvp(2).reachable("Orc") || pvp(2).reachable("Human") || !pvp(1).reachable("Gnome") || pvp(1).reachable("Troll") || !pvp(0).reachable("Human") {
		t.Error("the other side's rank gear")
	}
	if (&itemInfo{}).reachable("Orc") {
		t.Error("comes from nowhere")
	}
	c := parseExport("SIMLINE1;key=A-B;class=MAGE;race=Orc;level=60;prof=;v=2;want=fire;fights=boss;items=1:0:0:b")
	if a := parseExport(c.anonymous()); a.signature != c.signature || a.version != "2" {
		t.Error("version gets lost:", c.anonymous())
	}
}

func TestActivity(t *testing.T) {
	l := &activityLog{}
	c := parseExport("SIMLINE1;key=Secret-Realm;name=Secret;class=WARRIOR;level=60;want=fury,arms;fights=raid,pack;items=1:0:0:b,2:0:0:b")
	a := l.begin(true, c)
	a.plan([]plan{{p: &profile{Key: "fury", Name: "Fury"}}, {p: &profile{Key: "arms", Name: "Arms"}}}, c)
	a.set(0, "raid", "running")
	v := l.view().List[0]
	if len(v.Parts) != 4 || v.Parts[0].State != "running" || v.Parts[1].Fight != "pack" || v.Parts[1].State != "waiting" || v.State != "running" || v.Items != 2 {
		t.Errorf("%+v", v)
	}
	a.set(0, "raid", "done")
	a.set(0, "pack", "running")
	a.close(0)
	a.close(1)
	a.end(nil)
	v = l.view().List[0]
	if v.Parts[0].State != "done" || v.Parts[1].State != "error" || v.Parts[2].State != "error" || v.State != "done" || l.view().Count != 1 {
		t.Errorf("%+v", v)
	}
	out, _ := json.Marshal(l.view())
	if strings.Contains(string(out), "Secret") {
		t.Error("a name got into the overview")
	}
	for range 50 {
		l.begin(false, c).end(errors.New("x"))
	}
	if v := l.view(); len(v.List) != keepActivities || v.Count != 1 {
		t.Error(len(v.List), v.Count)
	}
	var none *activity // Simline.exe
	none.plan(nil, c)
	none.set(0, "raid", "done")
	none.close(0)
	if e := parseExport("SIMLINE1;key=A-B;class=WARRIOR;level=60;items="); len(e.fightsFor(&profile{Goal: goalSurvival})) != 1 || len(e.fightsFor(&profile{})) != 3 {
		t.Error("fights without ticks")
	}
}

// Icons are only for the site: with or without them it is the same job.
func TestIconsAreNoNewJob(t *testing.T) {
	a := parseExport("SIMLINE1;key=x;class=WARRIOR;level=60;items=1:0:0:b")
	b := parseExport("SIMLINE1;key=x;class=WARRIOR;level=60;ic=1:134400:4;items=1:0:0:b")
	if a.signature != b.signature || len(b.items) != 1 {
		t.Fatal(a.signature, b.signature)
	}
}
