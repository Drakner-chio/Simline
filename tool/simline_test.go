package main

import (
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
	if s.work(&engine{}) || s.state() != "" {
		t.Error("no job is no problem:", s.state())
	}
	code = http.StatusUnauthorized
	if s.work(&engine{}) || !strings.Contains(s.state(), "SIMLINE_SOURCE_KEY") {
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
			r := s.apply(raid, p.Cls)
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
