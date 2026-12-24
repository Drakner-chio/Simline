package main

// Lets a Simline server do the work. It gets items, talents, race, level and professions, never a name.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type remote struct {
	url, token string
	http       *http.Client
}

func newRemote(url, token string) *remote {
	if !strings.Contains(url, "://") {
		url = "http://" + url
	}
	return &remote{strings.TrimRight(url, "/"), token, &http.Client{Timeout: 30 * time.Second}}
}

func (r *remote) call(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, r.url+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var e struct{ Error string }
		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			return fmt.Errorf("%s", e.Error)
		}
		return fmt.Errorf("%s", resp.Status)
	}
	return json.Unmarshal(data, out)
}

func (r *remote) version() (string, error) {
	var s serverStatus
	err := r.call("GET", "/api/status", nil, &s)
	return s.Sim, err
}

// Sends the character and passes on every finished spec.
func (r *remote) run(c *character, opt options, log logger, got func(version, block string)) error {
	var j jobView
	if err := r.call("POST", "/api/jobs", jobRequest{Export: c.anonymous(), options: opt}, &j); err != nil {
		return err
	}
	lines, blocks, waiting, failures := 0, 0, -1, 0
	for {
		if j.State == "waiting" && j.Position != waiting {
			waiting = j.Position
			log("In der Warteschlange, Platz %d", waiting)
		}
		for ; lines < len(j.Log); lines++ {
			log("%s", j.Log[lines])
		}
		if j.Block != "" && j.Done != blocks {
			blocks = j.Done
			got(j.Sim, j.Block)
		}
		switch j.State {
		case "done":
			return nil
		case "error":
			return fmt.Errorf("%s", j.Error)
		}
		time.Sleep(time.Second)
		next := jobView{}
		if err := r.call("GET", "/api/jobs/"+j.ID, nil, &next); err != nil {
			// A short break in the network is no reason to give up.
			if failures++; failures > 30 {
				return err
			}
			continue
		}
		failures, j = 0, next
	}
}
