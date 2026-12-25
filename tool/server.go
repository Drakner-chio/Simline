package main

// The Simline server: one queue, one sim at a time on all the cores it may use.

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var web embed.FS

const (
	maxBody    = 1 << 20
	maxItems   = 800
	maxWaiting = 50
	keepJobs   = 24 * time.Hour
	simPorts   = 13350
)

type jobRequest struct {
	Export string `json:"export"`
	options
}

type itemView struct {
	Slot    int    `json:"slot"`
	ID      int32  `json:"id"`
	Name    string `json:"name"`
	Enchant string `json:"enchant,omitempty"`
}

type upgradeView struct {
	itemView
	Gain   float64 `json:"gain"`
	Source string  `json:"source"`
}

type profileView struct {
	Name      string        `json:"name"`
	Error     string        `json:"error,omitempty"`
	Seconds   float64       `json:"seconds"`
	Estimated bool          `json:"estimated"`
	Own       bool          `json:"own"`
	DPS       float64       `json:"dps"`
	Threat    float64       `json:"threat"`
	Taken     float64       `json:"taken"`
	Health    float64       `json:"health"`
	Worn      *float64      `json:"worn,omitempty"`
	Set       []itemView    `json:"set"`
	Upgrades  []upgradeView `json:"upgrades"`
}

type jobView struct {
	ID       string        `json:"id"`
	State    string        `json:"state"` // waiting, running, done, error
	Position int           `json:"position"`
	Done     int           `json:"done"`
	Total    int           `json:"total"`
	Seconds  float64       `json:"seconds"`
	Cached   bool          `json:"cached"`
	Sim      string        `json:"sim"`
	Error    string        `json:"error,omitempty"`
	Log      []string      `json:"log"`
	Block    string        `json:"block"` // for Results.lua
	Profiles []profileView `json:"profiles"`
}

type job struct {
	jobView
	char    *character
	opt     options
	hash    string
	created time.Time
}

type serverStatus struct {
	Version string `json:"version"`
	Sim     string `json:"sim"`
	Ready   bool   `json:"ready"`
	Threads int    `json:"threads"`
	Sims    int    `json:"sims"`
	Waiting int    `json:"waiting"`
	Running bool   `json:"running"`
	Token   bool   `json:"token"`
	Source  string `json:"source,omitempty"` // "ok", or what keeps the site's jobs from coming
	Error   string `json:"error,omitempty"`
}

type server struct {
	mu      sync.Mutex
	jobs    map[string]*job
	queue   []*job
	running *job
	wake    chan struct{}

	eng     *engine // only the worker touches it
	sim     string
	problem string
	sims    int
	away    bool // busy with a job of the site

	dir, token string
	src        *source
	log        activityLog
	cfg        *config
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func runServer() error {
	dir := env("SIMLINE_DATA", "/data")
	if err := os.MkdirAll(filepath.Join(dir, "cache"), 0o755); err != nil {
		return fmt.Errorf("%s ist nicht beschreibbar (Besitzer muss Benutzer %d sein): %w", dir, os.Getuid(), err)
	}
	s := newServer(dir, os.Getenv("SIMLINE_TOKEN"))
	s.src = newSource(os.Getenv("SIMLINE_SOURCE"), os.Getenv("SIMLINE_SOURCE_KEY"))
	if data, err := os.ReadFile(filepath.Join(dir, "simline.json")); err == nil {
		json.Unmarshal(data, s.cfg)
	}
	// The sims count up from here, clear of the server's own port, whatever an older simline.json says.
	s.cfg.Port = simPorts
	fmt.Printf("Simline-Server %s, %d Threads, simuliert mit WoWSims (https://github.com/wowsims/forever)\n", toolVersion, runtime.NumCPU())
	go s.work()
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		os.Exit(0) // The sim is in the same container and ends with it.
	}()
	srv := &http.Server{Addr: ":" + env("SIMLINE_PORT", "3345"), Handler: s.handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, WriteTimeout: time.Minute}
	return srv.ListenAndServe()
}

// Sims beside each other: about six threads each, or as many as asked for.
func simCount(threads int, asked string) int {
	if n, err := strconv.Atoi(asked); err == nil && n > 0 {
		return min(n, threads, 16)
	}
	return min(max(threads/6, 1), 8)
}

func newServer(dir, token string) *server {
	return &server{jobs: map[string]*job{}, wake: make(chan struct{}, 1), dir: dir, token: token, cfg: &config{Port: 3344}}
}

func checkHealth() int {
	c := http.Client{Timeout: 5 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + env("SIMLINE_PORT", "3345") + "/api/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func refuse(w http.ResponseWriter, code int, text string) {
	reply(w, code, map[string]string{"error": text})
}

func (s *server) allowed(r *http.Request) bool {
	if s.token == "" {
		return true
	}
	got, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !s.allowed(r) {
				refuse(w, http.StatusUnauthorized, "Schlüssel fehlt oder ist falsch")
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]bool{"ok": true}) })
	mux.HandleFunc("GET /api/status", guard(func(w http.ResponseWriter, r *http.Request) { reply(w, 200, s.status()) }))
	mux.HandleFunc("GET /api/activity", guard(func(w http.ResponseWriter, r *http.Request) { reply(w, 200, s.log.view()) }))
	mux.HandleFunc("GET /api/examples", guard(func(w http.ResponseWriter, r *http.Request) {
		data, _ := files.ReadFile("embed/examples.json")
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	mux.HandleFunc("POST /api/jobs", guard(s.post))
	mux.HandleFunc("GET /api/jobs/{id}", guard(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		j := s.jobs[r.PathValue("id")]
		if j == nil {
			refuse(w, http.StatusNotFound, "Auftrag nicht gefunden")
			return
		}
		reply(w, 200, s.view(j))
	}))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		data, _ := web.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(data)
	})
	return mux
}

func (s *server) status() serverStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	source := ""
	if s.src != nil {
		if source = s.src.state(); source == "" {
			source = "ok"
		}
	}
	return serverStatus{toolVersion, s.sim, s.sim != "", runtime.NumCPU(), s.sims, len(s.queue), s.running != nil || s.away, s.token != "", source, s.problem}
}

// Called with the lock held.
func (s *server) view(j *job) jobView {
	v := j.jobView
	for i, q := range s.queue {
		if q == j {
			v.Position = i + 1
			if s.running != nil {
				v.Position++
			}
		}
	}
	return v
}

func (s *server) post(w http.ResponseWriter, r *http.Request) {
	// Only the page itself and programs may send jobs, not another website in the same browser.
	if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host && o != "https://"+r.Host {
		refuse(w, http.StatusForbidden, "Aufträge nur von der eigenen Seite")
		return
	}
	var req jobRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
		refuse(w, http.StatusBadRequest, "Anfrage nicht lesbar")
		return
	}
	c := parseExport(strings.TrimSpace(req.Export))
	if !strings.HasPrefix(strings.TrimSpace(req.Export), "SIMLINE1;") || c == nil {
		refuse(w, http.StatusBadRequest, "Das ist kein Simline-Export")
		return
	}
	if _, ok := rules[c.class]; !ok || c.level < 1 || c.level > simLevel || len(c.items) == 0 || len(c.items) > maxItems {
		refuse(w, http.StatusBadRequest, "Klasse, Stufe oder Anzahl der Items passt nicht")
		return
	}
	for t, v := range c.talents {
		if t < 1 || t > 3 || !validTalents(v) {
			refuse(w, http.StatusBadRequest, "Talente nicht lesbar")
			return
		}
	}
	c.name = ""
	sum := sha256.Sum256([]byte(c.signature + wornKey(c) + fmt.Sprintf("|%t|%t|%q", req.Fast, req.OwnOnly, req.Profiles)))
	j := &job{char: c, opt: req.options, hash: hex.EncodeToString(sum[:16]), created: time.Now()}
	id := make([]byte, 12)
	rand.Read(id)
	j.ID, j.State, j.Log = hex.EncodeToString(id), "waiting", []string{}

	s.mu.Lock()
	defer s.mu.Unlock()
	for id, old := range s.jobs {
		if time.Since(old.created) > keepJobs && (old.State == "done" || old.State == "error") {
			delete(s.jobs, id)
		}
	}
	// The same job twice is worked out once.
	for _, q := range append([]*job{s.running}, s.queue...) {
		if q != nil && q.hash == j.hash {
			reply(w, 200, s.view(q))
			return
		}
	}
	if len(s.queue) >= maxWaiting {
		refuse(w, http.StatusTooManyRequests, "Die Warteschlange ist voll, bitte später nochmal")
		return
	}
	s.jobs[j.ID] = j
	s.queue = append(s.queue, j)
	select {
	case s.wake <- struct{}{}:
	default:
	}
	reply(w, http.StatusAccepted, s.view(j))
}

func validTalents(t string) bool {
	return len(t) <= 64 && strings.Trim(t, "0123456789-") == "" && strings.Count(t, "-") <= 2
}

// What is worn changes the comparison in the result, not the sets.
func wornKey(c *character) string {
	var b strings.Builder
	for _, it := range c.items {
		if strings.HasPrefix(it.where, "e") {
			b.WriteString("|" + it.where + "=" + strconv.Itoa(int(it.id)) + ":" + strconv.Itoa(int(it.enchant)))
		}
	}
	return b.String()
}

// Installs, updates and restarts the sim when needed.
func (s *server) prepare(check bool) error {
	if s.eng != nil && !s.eng.alive() {
		fmt.Println("Die Sim antwortet nicht, starte sie neu.")
		s.eng.stop()
		s.eng = nil
	}
	if check || s.eng == nil {
		before := s.cfg.SimZipHash
		if err := ensureSim(s.dir, s.cfg, nil); err != nil {
			return err
		}
		if s.cfg.SimZipHash != before {
			s.cfg.save(s.dir)
			if s.eng != nil {
				s.eng.stop()
				s.eng = nil
			}
		}
	}
	if s.eng == nil {
		e, err := startEngine(s.dir, s.cfg.Port, simCount(runtime.NumCPU(), os.Getenv("SIMLINE_SIMS")))
		if err != nil {
			return err
		}
		s.eng = e
		fmt.Printf("Sim bereit: %s, %d nebeneinander\n", e.version, len(e.sims))
		s.mu.Lock()
		s.sims = len(e.sims)
		s.mu.Unlock()
	}
	return nil
}

func (s *server) work() {
	var checked time.Time
	for {
		check := time.Since(checked) > 12*time.Hour
		err := s.prepare(check)
		s.mu.Lock()
		s.problem = ""
		if err != nil {
			s.sim, s.problem = "", err.Error()
		} else {
			s.sim = s.eng.version
		}
		s.mu.Unlock()
		if err != nil {
			fmt.Println("Fehler:", err)
			time.Sleep(time.Minute)
			continue
		}
		if check {
			checked = time.Now()
		}
		if !s.next() {
			wait := time.Hour
			if s.src != nil {
				s.setRunning(true)
				worked := s.src.work(s.eng, &s.log)
				s.setRunning(false)
				if worked {
					continue
				}
				if wait = 5 * time.Second; s.src.state() != "" {
					wait = 30 * time.Second
				}
			}
			select {
			case <-s.wake:
			case <-time.After(wait):
			}
		}
	}
}

// While a job of the site is asked for or done; an empty look takes a moment only.
func (s *server) setRunning(on bool) {
	s.mu.Lock()
	s.away = on
	s.mu.Unlock()
}

func (s *server) cachePath(j *job) string {
	return filepath.Join(s.dir, "cache", toolVersion+"_"+s.eng.version+"_"+j.hash+".json")
}

// Takes the next job, and says whether there was one.
func (s *server) next() bool {
	s.mu.Lock()
	if len(s.queue) == 0 {
		s.mu.Unlock()
		return false
	}
	j := s.queue[0]
	s.queue, s.running = s.queue[1:], j
	j.State, j.Sim = "running", s.eng.version
	s.mu.Unlock()

	if data, err := os.ReadFile(s.cachePath(j)); err == nil {
		var v jobView
		if json.Unmarshal(data, &v) == nil {
			s.mu.Lock()
			v.ID, v.Cached = j.ID, true
			j.jobView, s.running = v, nil
			s.mu.Unlock()
			return true
		}
	}
	start := time.Now()
	fmt.Printf("%s Auftrag %s: %s Stufe %d, %d Items\n", start.Format("02.01. 15:04:05"), j.ID[:6], j.char.class, j.char.level, len(j.char.items))
	log := func(f string, v ...any) {
		s.mu.Lock()
		j.Log = append(j.Log[:len(j.Log):len(j.Log)], fmt.Sprintf(f, v...))
		s.mu.Unlock()
	}
	j.opt.act = s.log.begin(false, j.char)
	_, err := s.eng.runCharacter(j.char, j.opt, log, func(r *charResult) {
		block := renderChar(r)
		var views []profileView
		for _, o := range r.done {
			views = append(views, s.eng.profileView(o))
		}
		s.mu.Lock()
		j.Block, j.Profiles, j.Done, j.Total, j.Seconds = block, views, len(r.done), r.total, time.Since(start).Seconds()
		s.mu.Unlock()
	})
	j.opt.act.end(err)
	s.mu.Lock()
	j.Seconds = time.Since(start).Seconds()
	if err != nil {
		j.State, j.Error = "error", err.Error()
	} else {
		j.State = "done"
	}
	s.running = nil
	v := j.jobView
	s.mu.Unlock()
	fmt.Printf("  %s nach %.0f s %s\n", v.State, v.Seconds, v.Error)
	if err == nil {
		data, _ := json.Marshal(v)
		if err := writeFile(s.cachePath(j), string(data)); err != nil {
			fmt.Println("Zwischenspeicher:", err)
		}
		s.cleanCache()
	}
	return true
}

// Results of older sims, or a month old.
func (s *server) cleanCache() {
	old, _ := filepath.Glob(filepath.Join(s.dir, "cache", "*.json"))
	for _, f := range old {
		st, err := os.Stat(f)
		if err == nil && (!strings.HasPrefix(filepath.Base(f), toolVersion+"_"+s.eng.version+"_") || time.Since(st.ModTime()) > 30*24*time.Hour) {
			os.Remove(f)
		}
	}
}

func (a *engine) profileView(o *outcome) profileView {
	v := profileView{Name: o.p.Name, Error: o.err, Seconds: o.seconds, Estimated: o.estimated, Own: o.ownTalents, DPS: o.abs.dps, Threat: o.abs.threat, Taken: o.abs.taken, Health: o.abs.health,
		Set: []itemView{}, Upgrades: []upgradeView{}}
	if o.err != "" {
		return v
	}
	if o.worn != nil {
		w := o.worn.score
		v.Worn = &w
	}
	for slot, i := range o.best {
		if i >= 0 {
			it := o.pool[i]
			v.Set = append(v.Set, itemView{wowSlot[slot], it.id, a.db.items[it.id].Name, a.db.enchantName[it.enchant]})
		}
	}
	for i, u := range o.upgrades {
		if i == 15 {
			break
		}
		v.Upgrades = append(v.Upgrades, upgradeView{itemView{Slot: wowSlot[u.slot], ID: u.id, Name: a.db.items[u.id].Name}, u.gain, u.source})
	}
	return v
}
