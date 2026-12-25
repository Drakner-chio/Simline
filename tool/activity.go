package main

// What the server is working on and what it did lately, for its page. Only in memory, and without anything that says
// whose character it was: no name comes here, and neither items nor results are kept.

import (
	"slices"
	"sync"
	"time"
)

const keepActivities = 30

type part struct {
	Spec    string  `json:"spec"`
	Fight   string  `json:"fight"` // raid, boss, pack, or empty for an estimate
	State   string  `json:"state"` // waiting, running, done, error
	Seconds float64 `json:"seconds"`
	plan    int
	started time.Time
}

type activity struct {
	Site    bool      `json:"site"` // fetched from the website, not sent to this server
	Class   string    `json:"class"`
	Level   int       `json:"level"`
	Items   int       `json:"items"`
	Started time.Time `json:"started"`
	Seconds float64   `json:"seconds"`
	State   string    `json:"state"` // running, done, error
	Error   string    `json:"error,omitempty"`
	Parts   []part    `json:"parts"`

	log *activityLog
}

type activityLog struct {
	mu      sync.Mutex
	list    []*activity // newest first
	count   int
	seconds float64
}

type activityView struct {
	List    []activity `json:"list"`
	Count   int        `json:"count"` // finished since the start
	Average float64    `json:"average"`
}

func (l *activityLog) begin(site bool, c *character) *activity {
	a := &activity{Site: site, Class: c.class, Level: c.level, Items: len(c.items), Started: time.Now(), State: "running", Parts: []part{}, log: l}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.list = append([]*activity{a}, l.list...)
	l.list = l.list[:min(len(l.list), keepActivities)]
	return a
}

func (l *activityLog) view() activityView {
	l.mu.Lock()
	defer l.mu.Unlock()
	v := activityView{List: []activity{}, Count: l.count}
	if l.count > 0 {
		v.Average = l.seconds / float64(l.count)
	}
	for _, a := range l.list {
		x := *a
		x.Parts = slices.Clone(a.Parts)
		if x.State == "running" {
			x.Seconds = time.Since(x.Started).Seconds()
		}
		for i := range x.Parts {
			if x.Parts[i].State == "running" {
				x.Parts[i].Seconds = time.Since(x.Parts[i].started).Seconds()
			}
		}
		v.List = append(v.List, x)
	}
	return v
}

// The methods below do nothing without an activity: Simline.exe has no page to show one on.

func (a *activity) plan(plans []plan, c *character) {
	if a == nil {
		return
	}
	a.log.mu.Lock()
	defer a.log.mu.Unlock()
	for i, x := range plans {
		fights := []string{""}
		if x.p.Goal != goalEstimate && c.level >= simLevel {
			fights = c.fightsFor(x.p)
		}
		for _, f := range fights {
			a.Parts = append(a.Parts, part{Spec: x.p.Name, Fight: f, State: "waiting", plan: i})
		}
	}
}

func (a *activity) set(plan int, fight, state string) {
	if a == nil {
		return
	}
	a.log.mu.Lock()
	defer a.log.mu.Unlock()
	for i := range a.Parts {
		p := &a.Parts[i]
		if p.plan != plan || p.Fight != fight {
			continue
		}
		if state == "running" {
			p.started = time.Now()
		} else if !p.started.IsZero() {
			p.Seconds = time.Since(p.started).Seconds()
		}
		p.State = state
	}
}

// A spec is through: what is not done by now did not work.
func (a *activity) close(plan int) {
	if a == nil {
		return
	}
	a.log.mu.Lock()
	defer a.log.mu.Unlock()
	for i := range a.Parts {
		if p := &a.Parts[i]; p.plan == plan && p.State != "done" {
			p.State = "error"
		}
	}
}

func (a *activity) end(err error) {
	a.log.mu.Lock()
	defer a.log.mu.Unlock()
	a.Seconds, a.State = time.Since(a.Started).Seconds(), "done"
	if err != nil {
		a.State, a.Error = "error", err.Error()
		return
	}
	a.log.count++
	a.log.seconds += a.Seconds
}
