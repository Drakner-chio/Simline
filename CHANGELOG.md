# Changelog

## 0.9.0

- For a history of sims on a site: the result tells the talents a spec was simmed with, and a click on "Sim now" also hands on the icons and qualities of the items. Icons are no reason for a new sim.
- Fixed: "Your sim should be done" came too early, so the first reload was for nothing and the hint came again. It now appears once per click, the window says when the sim will be done, and the addon learns from every sim how fast the computer is.

## 0.8.2

- Server: its page shows what is being simmed right now, spec by spec and fight by fight, and the last 30 sims with their times. Kept in memory only, without names, items or results.
- Nothing new in the addon.

## 0.8.1

- Fixed: the reload buttons did nothing, because the game blocks a reload that comes from an addon. The game now does it itself. In combat the addon asks you to type `/reload`.
- The hint that a sim should be done comes later for tanks, whose sims take longer.

## 0.8.0

- New: "Worth getting" shows armor sets you are up to three pieces away from, when the pieces together with their bonus beat what you have. Hover the line to see which pieces are missing and where they come from.
- Click "Sim now" once to get them; results from before stay as they are.
- Update the server before the addon.

## 0.7.0

- New: "Buffs & group" in the window. Tick the classes and buffs you play with, once for dungeons and once for raids, or take them from the group you are in. Food, weapon oils, flasks, elixirs and potions can be ticked, too. Remembered per character.
- The dungeon sims keep rogue poisons and warlock stones now; they were missing.
- Update the server before the addon.

## 0.6.1

- New: a minimap button that opens the window, and an entry in the minimap's addon menu. `/simline minimap` hides or shows the button.
- "Sim now" asks before it reloads the interface.

## 0.6.0

- New: nothing is simmed by itself any more. Tick specs and fights on the left of the window and click "Sim now"; that reloads the interface and hands the job on. A relog or a plain /reload no longer starts a sim.
- The ticks are remembered per character. Only what is ticked is worked out, so a single spec is done much faster.
- The window lists every spec of your class, also those not simmed yet.
- The server and Simline.exe honour the ticks. Update the server before the addon.

## 0.5.0

- New: every simmed spec also gets its best sets for dungeons: a boss (one target, about 60 seconds) and packs (four targets, about 30 seconds). Three buttons in the window switch between raid boss, dungeon boss and dungeon cleave.
- The dungeon sims come without raid buffs, flasks, elixirs and potions: Fortitude, sunders on the boss, food and weapon oils or stones, and what the class brings itself.
- For dungeons only items from the pre-raid lists are suggested, where a spec has such lists.

## 0.4.1

- The addon now shows up in its own category in the AddOn list, together with the author's other addons.
- Simline has a logo: in the addon list, on the server's web page and in Unraid.
- The window names the items WoWSims does not know.

## 0.4.0

- The addon speaks English on every client that is not German.
- One addon folder instead of two: results now go into `Simline`. The old `SimlineData` folder can be deleted.
- New: with a companion app that delivers the results, a small bar with a button tells you when reloading is worth it.
- New: a reload button in the window when your gear has changed, and `/simline share off` for characters an app shall not upload.
- Server: `SIMLINE_SOURCE` and `SIMLINE_SOURCE_KEY` let it fetch jobs from a website, so it needs no open port to the outside.

## 0.3.1

- Server: several specs are worked out at the same time, each sim on cores of its own. `SIMLINE_SIMS` sets how many.

## 0.3.0

- New: a server that does the computing, as a Docker image with a web page, a queue and a cache for finished jobs.
- New: `"server"` in `simline.json` lets Simline.exe use that server. Character names stay on your computer.

## 0.2.0

- New: every class. All damage and tank specs are simmed at level 60.
- New: healers and characters below level 60 get an estimate by stat weights, marked as such.
- Specs whose talents Simline has seen on your character come first.

## 0.1.0

- First version for warriors: best sets from bags and bank, upgrades from the BiS lists, one click to put a set on.
