package main

// Writes the results as a Lua file the game reads at /reload.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func luaString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", "").Replace(s) + `"`
}

func luaItem(it ownedItem) string {
	return fmt.Sprintf("{ id = %d, e = %d, s = %d }", it.id, it.enchant, it.suffix)
}

func (v verdict) lua() string {
	return fmt.Sprintf("{ score = %.2f, dps = %.2f, threat = %.2f, taken = %.2f, health = %.2f }", v.score, v.dps, v.threat, v.taken, v.health)
}

type charResult struct {
	char    *character
	unknown []int32
	at      time.Time
	done    []*outcome
	total   int
}

// The whole file from each character's block.
func renderLua(version string, blocks map[string]string) string {
	var b strings.Builder
	b.WriteString("-- Geschrieben von Simline.exe, nicht von Hand ändern.\nSimlineResults = {\n")
	fmt.Fprintf(&b, "  format = 1,\n  sim = %s,\n  chars = {\n", luaString(version))
	keys := make([]string, 0, len(blocks))
	for k := range blocks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "    [%s] = %s,\n", luaString(k), blocks[k])
	}
	b.WriteString("  },\n}\n")
	return b.String()
}

// One character's results. Holds no name, so a server can write it without knowing whose it is.
func renderChar(r *charResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "{\n      t = %d, total = %d, bank = %t,\n      owned = %s,\n      want = %s,\n      unknown = {", r.at.Unix(), r.total, r.char.bankSeen, luaString(r.char.owned), luaString(r.char.ticked()))
	for _, id := range r.unknown {
		fmt.Fprintf(&b, " %d,", id)
	}
	b.WriteString(" },\n      profiles = {\n")
	{
		for _, o := range r.done {
			fmt.Fprintf(&b, "        { key = %s, name = %s,", luaString(o.p.Key), luaString(o.p.Name))
			if o.err != "" {
				fmt.Fprintf(&b, " err = %s },\n", luaString(o.err))
				continue
			}
			if o.fight != "" {
				fmt.Fprintf(&b, " fight = %s,", luaString(o.fight))
			}
			luaOutcome(&b, o)
			if len(o.scenes) > 0 {
				b.WriteString("          scenes = {\n")
				for _, x := range dungeon {
					if d := o.scenes[x.Key]; d != nil {
						fmt.Fprintf(&b, "          %s = {", x.Key)
						luaOutcome(&b, d)
						b.WriteString("          },\n")
					}
				}
				b.WriteString("          },\n")
			}
			b.WriteString("        },\n")
		}
	}
	b.WriteString("      },\n    }")
	return b.String()
}

// What one fight came to.
func luaOutcome(b *strings.Builder, o *outcome) {
	fmt.Fprintf(b, " own = %t, est = %t, dps = %.1f, threat = %.1f, taken = %.1f, health = %.0f,\n          set = {", o.ownTalents, o.estimated, o.abs.dps, o.abs.threat, o.abs.taken, o.abs.health)
	for slot, i := range o.best {
		if i >= 0 {
			fmt.Fprintf(b, " [%d] = %s,", wowSlot[slot], luaItem(o.pool[i]))
		}
	}
	b.WriteString(" },\n")
	if o.worn != nil {
		fmt.Fprintf(b, "          worn = %s,\n", o.worn.lua())
	}
	b.WriteString("          alts = {")
	for i, a := range o.alts {
		if i == 12 {
			break
		}
		fmt.Fprintf(b, " { slot = %d, d = %.2f, item = %s },", wowSlot[a.slot], a.diff, luaItem(a.item))
	}
	b.WriteString(" },\n          upgrades = {\n")
	for i, u := range o.upgrades {
		if i == 15 {
			break
		}
		fmt.Fprintf(b, "            { id = %d, slot = %d, gain = %.2f, src = %s, list = %s },\n", u.id, wowSlot[u.slot], u.gain, luaString(u.source), luaString(strings.Join(u.lists, ", ")))
	}
	b.WriteString("          },\n          setups = {\n")
	for _, u := range o.setUpgrades {
		fmt.Fprintf(b, "            { id = %d, name = %s, n = %d, gain = %.2f, items = {", u.id, luaString(u.name), u.pieces, u.gain)
		for _, i := range u.items {
			fmt.Fprintf(b, " { id = %d, slot = %d, src = %s },", i.id, wowSlot[i.slot], luaString(i.source))
		}
		b.WriteString(" } },\n")
	}
	b.WriteString("          },\n          lists = {")
	for _, l := range o.p.Lists {
		n := o.missing[l.Name]
		fmt.Fprintf(b, " { name = %s, have = %d, of = %d },", luaString(l.Name), n[0], n[1])
	}
	b.WriteString(" },\n")
}

// Written beside and renamed, so the game never reads half a file.
func writeFile(path, text string) error {
	tmp := path + ".tmp"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
