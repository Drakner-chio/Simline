// Simline: sims what your characters own with WoWSims and hands the best sets to the addon.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var toolVersion = "0.7.0"

func savedFiles(wow string) []string {
	m, _ := filepath.Glob(filepath.Join(wow, "WTF", "Account", "*", "SavedVariables", "Simline.lua"))
	return m
}

func fail(in *bufio.Reader, err error) {
	fmt.Println("\nFehler:", err)
	fmt.Print("Enter zum Schließen ...")
	in.ReadString('\n')
	os.Exit(1)
}

func main() {
	once := flag.Bool("once", false, "einmal rechnen und beenden")
	wow := flag.String("wow", "", "Pfad zum _forever_-Ordner")
	serve := flag.Bool("server", false, "als Rechenserver laufen")
	health := flag.Bool("health", false, "prüft den laufenden Server")
	flag.Parse()
	if *health {
		os.Exit(checkHealth())
	}
	if *serve {
		if err := runServer(); err != nil {
			fmt.Println("Fehler:", err)
			os.Exit(1)
		}
		return
	}
	in := bufio.NewReader(os.Stdin)
	exe, err := os.Executable()
	if err != nil {
		fail(in, err)
	}
	dir := filepath.Dir(exe)
	fmt.Printf("Simline %s – rechnet mit WoWSims (https://github.com/wowsims/forever)\n", toolVersion)

	cfg := &config{Port: 3344}
	if data, err := os.ReadFile(filepath.Join(dir, "simline.json")); err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			fail(in, fmt.Errorf("simline.json: %w", err))
		}
	}
	if *wow != "" {
		cfg.WowPath = *wow
	}
	if !isWow(cfg.WowPath) {
		cfg.WowPath = findWow()
	}
	for !isWow(cfg.WowPath) {
		fmt.Print("Wo liegt WoW Forever? Pfad zum Ordner _forever_: ")
		l, err := in.ReadString('\n')
		if err != nil {
			fail(in, fmt.Errorf("WoW-Ordner nicht gefunden"))
		}
		cfg.WowPath = strings.Trim(strings.TrimSpace(l), `"`)
	}
	fmt.Println("WoW:", cfg.WowPath)
	out := filepath.Join(cfg.WowPath, "Interface", "AddOns", "Simline", "Results.lua")
	say := func(f string, v ...any) { fmt.Printf(f+"\n", v...) }
	blocks, version := map[string]string{}, ""
	write := func(key, block string) {
		blocks[key] = block
		if err := writeFile(out, renderLua(version, blocks)); err != nil {
			fmt.Println("Ergebnisse lassen sich nicht schreiben:", err)
		}
	}
	var work func(c *character) error
	if cfg.Server != "" {
		srv := newRemote(cfg.Server, cfg.ServerToken)
		if version, err = srv.version(); err != nil {
			fail(in, fmt.Errorf("Simline-Server %s: %w", cfg.Server, err))
		}
		fmt.Printf("Es rechnet der Server %s, Sim %s\n", cfg.Server, version)
		work = func(c *character) error {
			return srv.run(c, cfg.options, say, func(v, block string) { version = v; write(c.key, block) })
		}
	} else {
		if err := ensureSim(dir, cfg, in); err != nil {
			fail(in, err)
		}
		eng, err := startEngine(dir, cfg.Port, 1)
		if err != nil {
			fail(in, err)
		}
		defer eng.stop()
		version = eng.version
		fmt.Println("Sim:", version)
		work = func(c *character) error {
			_, err := eng.runCharacter(c, cfg.options, say, func(r *charResult) { write(c.key, renderChar(r)) })
			return err
		}
	}
	cfg.save(dir)

	fmt.Println("Bereit. Im Spiel /simline öffnen und auf „Simulieren“ klicken, dann rechne ich. Fenster offen lassen.")
	stamps, done := map[string]time.Time{}, map[string]string{}
	for {
		for _, f := range savedFiles(cfg.WowPath) {
			st, err := os.Stat(f)
			if err != nil || st.ModTime().Equal(stamps[f]) || time.Since(st.ModTime()) < time.Second {
				continue
			}
			data, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			stamps[f] = st.ModTime()
			for _, c := range parseExports(string(data)) {
				if done[c.key] == c.signature {
					continue
				}
				done[c.key] = c.signature
				fmt.Printf("\n%s\n", c.name)
				if err := work(c); err != nil {
					// Asked again at the next click.
					delete(done, c.key)
					fmt.Println("Fehler:", err)
					continue
				}
				fmt.Print("\n>>> Fertig. Jetzt im Spiel /reload, dann /simline.\a\n")
			}
		}
		if *once {
			return
		}
		time.Sleep(time.Second)
	}
}
