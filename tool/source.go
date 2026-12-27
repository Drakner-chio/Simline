package main

// Fetches jobs from a website instead of waiting for them, so nothing at home has to be reachable from outside.
// The site hands out characters without names; the results go back and are not kept here.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type source struct {
	url, key string
	http     *http.Client
	mu       sync.Mutex
	problem  string
}

func newSource(url, key string) *source {
	if url == "" {
		return nil
	}
	return &source{url: strings.TrimRight(url, "/") + "/api/simline/worker/", key: key, http: &http.Client{Timeout: 30 * time.Second}}
}

var errNoJob = errors.New("no job")

func (s *source) post(path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", s.url+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Simline/"+toolVersion)
	resp, err := s.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return json.Unmarshal(data, out)
	case http.StatusNoContent:
		return errNoJob
	case http.StatusUnauthorized:
		return errors.New("der Schlüssel (SIMLINE_SOURCE_KEY) stimmt nicht")
	case http.StatusNotFound:
		return errors.New("die Seite nimmt noch keine Sims an")
	}
	return fmt.Errorf("HTTP %d", resp.StatusCode)
}

// Says a problem once, not at every try.
func (s *source) note(err error) {
	text := ""
	if err != nil {
		text = err.Error()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if text != s.problem {
		if text != "" {
			fmt.Println("Aufträge abholen:", text)
		} else {
			fmt.Println("Aufträge abholen: läuft")
		}
	}
	s.problem = text
}

func (s *source) state() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.problem
}

type sourceJob struct {
	ID     string `json:"id"`
	Export string `json:"export"`
	Fast   bool   `json:"fast"`
}

// Takes and does one job. Says whether there was one.
func (s *source) work(eng *engine, log *activityLog) bool {
	var j sourceJob
	err := s.post("next", map[string]any{"version": toolVersion, "sim": eng.version}, &j)
	if errors.Is(err, errNoJob) {
		s.note(nil)
		return false
	}
	s.note(err)
	if err != nil {
		return false
	}
	answer, start := map[string]any{}, time.Now()
	c := parseExport(j.Export)
	if c == nil {
		answer["error"] = "Export nicht lesbar"
	} else {
		fmt.Printf("%s Auftrag von der Seite: %s Stufe %d, %d Items\n", start.Format("02.01. 15:04:05"), c.class, c.level, len(c.items))
		c.name = ""
		quiet := func(string, ...any) {}
		act := log.begin(true, c)
		r, err := eng.runCharacter(c, options{Fast: j.Fast, act: act}, quiet, func(r *charResult) {
			var got struct{ Wanted bool }
			s.post(j.ID+"/progress", map[string]int{"done": len(r.done), "total": r.total}, &got)
		})
		act.end(err)
		if err != nil {
			answer["error"] = err.Error()
		} else {
			answer["result"] = eng.resultJSON(r)
		}
	}
	// The site gives the job out again after a while, should all of these fail.
	for try := 0; try < 5; try++ {
		var got struct{ Wanted bool }
		if err = s.post(j.ID+"/result", answer, &got); err == nil {
			break
		}
		time.Sleep(time.Duration(try+1) * 5 * time.Second)
	}
	fmt.Printf("  nach %.0f s zurückgeschickt %v\n", time.Since(start).Seconds(), map[bool]string{true: "", false: fmt.Sprint(answer["error"])}[answer["error"] == nil])
	s.note(err)
	return true
}

// A result as the site stores it: the addon's own structure plus the names of items and enchants.
func (a *engine) resultJSON(r *charResult) map[string]any {
	type m = map[string]any
	profiles := []m{}
	for _, o := range r.done {
		profiles = append(profiles, a.outcomeJSON(o))
	}
	unknown := r.unknown
	if unknown == nil {
		unknown = []int32{}
	}
	return m{"sim": a.version, "t": r.at.Unix(), "took": int(time.Since(r.at).Seconds()), "total": r.total, "bank": r.char.bankSeen, "owned": r.char.owned, "want": r.char.ticked(), "unknown": unknown, "profiles": profiles}
}

func (a *engine) outcomeJSON(o *outcome) map[string]any {
	type m = map[string]any
	p := m{"key": o.p.Key, "name": o.p.Name}
	if o.err != "" {
		p["err"] = o.err
		return p
	}
	set, alts, ups, lists := []m{}, []m{}, []m{}, []m{}
	for slot, i := range o.best {
		if i >= 0 {
			it := o.pool[i]
			set = append(set, m{"slot": wowSlot[slot], "id": it.id, "e": it.enchant, "s": it.suffix, "name": a.db.items[it.id].Name, "ench": a.db.enchantName[it.enchant]})
		}
	}
	for i, x := range o.alts {
		if i < 12 {
			alts = append(alts, m{"slot": wowSlot[x.slot], "d": round2(x.diff), "item": m{"id": x.item.id, "e": x.item.enchant, "s": x.item.suffix}})
		}
	}
	for i, u := range o.upgrades {
		if i < 15 {
			ups = append(ups, m{"id": u.id, "slot": wowSlot[u.slot], "gain": round2(u.gain), "src": u.source, "list": strings.Join(u.lists, ", "), "name": a.db.items[u.id].Name})
		}
	}
	setups := []m{}
	for _, u := range o.setUpgrades {
		items := []m{}
		for _, i := range u.items {
			items = append(items, m{"id": i.id, "slot": wowSlot[i.slot], "src": i.source, "name": a.db.items[i.id].Name})
		}
		setups = append(setups, m{"id": u.id, "name": u.name, "n": u.pieces, "gain": round2(u.gain), "items": items})
	}
	for _, l := range o.p.Lists {
		n := o.missing[l.Name]
		lists = append(lists, m{"name": l.Name, "have": n[0], "of": n[1]})
	}
	more := m{"own": o.ownTalents, "talents": o.talents, "est": o.estimated, "dps": round2(o.abs.dps), "threat": round2(o.abs.threat), "taken": round2(o.abs.taken), "health": round2(o.abs.health),
		"set": set, "alts": alts, "upgrades": ups, "setups": setups, "lists": lists}
	for k, v := range more {
		p[k] = v
	}
	if w := o.worn; w != nil {
		p["worn"] = m{"score": round2(w.score), "dps": round2(w.dps), "threat": round2(w.threat), "taken": round2(w.taken), "health": round2(w.health)}
	}
	if o.fight != "" {
		p["fight"] = o.fight
	}
	if len(o.scenes) > 0 {
		scenes := m{}
		for k, d := range o.scenes {
			v := a.outcomeJSON(d)
			delete(v, "key")
			delete(v, "name")
			scenes[k] = v
		}
		p["scenes"] = scenes
	}
	return p
}

func round2(v float64) float64 {
	return float64(int64(v*100+map[bool]float64{true: .5, false: -.5}[v >= 0])) / 100
}
