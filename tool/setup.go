package main

// Finds the game, and gets the official WoWSims program from its GitHub releases.

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type config struct {
	WowPath string `json:"wowPath"` // the _forever_ folder
	options
	Server      string `json:"server"` // http://unraid:3345: the Simline server does the work
	ServerToken string `json:"serverToken"`
	SimZipHash  string `json:"simZipHash"` // the release that is installed
	Port        int    `json:"port"`
}

func (c *config) save(dir string) {
	data, _ := json.MarshalIndent(c, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "simline.json"), data, 0o644); err != nil {
		fmt.Println("simline.json lässt sich nicht speichern:", err)
	}
}

func isWow(p string) bool {
	st, err := os.Stat(filepath.Join(p, "WTF", "Account"))
	return err == nil && st.IsDir()
}

func findWow() string {
	for d := 'C'; d <= 'Z'; d++ {
		for _, p := range []string{`Program Files (x86)\World of Warcraft`, `Program Files\World of Warcraft`, `World of Warcraft`, `Games\World of Warcraft`, `Spiele\World of Warcraft`, `Battle.net\World of Warcraft`} {
			if f := string(d) + `:\` + p + `\_forever_`; isWow(f) {
				return f
			}
		}
	}
	return ""
}

const releases = "https://github.com/wowsims/forever/releases/latest/download/"

func fetch(url string, limit time.Duration) ([]byte, error) {
	resp, err := (&http.Client{Timeout: limit}).Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func simExe(dir string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(dir, "wowsimforever.exe")
	}
	return filepath.Join(dir, "wowsimforever")
}

// Installs or updates the sim. The first download is asked for, except on a server, which has nobody to ask (in is nil). Without internet the installed one stays.
func ensureSim(dir string, cfg *config, in *bufio.Reader) error {
	_, err := os.Stat(simExe(dir))
	installed := err == nil
	name := fmt.Sprintf("wowsimforever_%s_%s.zip", runtime.GOOS, runtime.GOARCH)
	sums, err := fetch(releases+"checksums.txt", 20*time.Second)
	if err != nil {
		if installed {
			fmt.Println("Keine Update-Prüfung möglich, nutze die vorhandene Sim.")
			return nil
		}
		return fmt.Errorf("WoWSims nicht erreichbar: %w", err)
	}
	want := ""
	for _, l := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		if installed {
			return nil
		}
		return fmt.Errorf("kein Release für dieses System gefunden")
	}
	if installed && want == cfg.SimZipHash {
		return nil
	}
	if !installed {
		fmt.Printf("Die Sim fehlt noch. Quelle: %s%s (ca. 30 MB)\n", releases, name)
		a := "j"
		if in != nil {
			fmt.Print("Jetzt laden? (j/n) ")
			a, _ = in.ReadString('\n')
		}
		if a = strings.ToLower(strings.TrimSpace(a)); a != "j" && a != "ja" && a != "y" {
			return fmt.Errorf("ohne Sim geht es nicht")
		}
	}
	fmt.Println("Lade aktuelle WoWSims-Version ...")
	data, err := fetch(releases+name, 15*time.Minute)
	if err == nil {
		err = installSim(dir, data, want)
	}
	if err != nil {
		if installed {
			fmt.Println("Update hat nicht geklappt, nutze die vorhandene Sim:", err)
			return nil
		}
		return err
	}
	cfg.SimZipHash = want
	return nil
}

func installSim(dir string, data []byte, want string) error {
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want {
		return fmt.Errorf("Prüfsumme stimmt nicht, Datei verworfen")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	target := simExe(dir)
	for _, f := range z.File {
		if filepath.Base(f.Name) != filepath.Base(target) {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		tmp, err := os.OpenFile(target+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(tmp, r); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		os.Remove(target)
		return os.Rename(target+".new", target)
	}
	return fmt.Errorf("im Release fehlt %s", filepath.Base(target))
}

func startSim(dir string, port int, group *cpuSet) (*exec.Cmd, *simClient, string, error) {
	addr := fmt.Sprintf("localhost:%d", port)
	cl := newSimClient("http://" + addr)
	cmd := exec.Command(simExe(dir), "-launch=false", "-nvc", "-host", addr)
	cmd.Env = append(os.Environ(), "DO_NOT_TRACK=1")
	if err := startOn(cmd, group); err != nil {
		return nil, nil, "", err
	}
	for i := 0; i < 120; i++ {
		time.Sleep(250 * time.Millisecond)
		if data, err := cl.get("/version"); err == nil {
			var v struct{ Version string }
			json.Unmarshal(data, &v)
			return cmd, cl, v.Version, nil
		}
	}
	cmd.Process.Kill()
	cmd.Wait()
	return nil, nil, "", fmt.Errorf("die Sim startet nicht (Port %d belegt?)", port)
}
