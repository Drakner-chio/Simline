-- Simline: German is written in the code, every other client gets English.

local _, ns = ...
local german = GetLocale() == "deDE"

ns.L = setmetatable({}, { __index = function(_, k) return k end })
if not german then
    for k, v in pairs({
        ["angelegt"] = "worn",
        ["Tasche"] = "bags",
        ["Bank"] = "bank",
        ["fehlt"] = "missing",
        ["Kopf"] = "Head",
        ["Hals"] = "Neck",
        ["Schulter"] = "Shoulder",
        ["Brust"] = "Chest",
        ["Taille"] = "Waist",
        ["Beine"] = "Legs",
        ["Füße"] = "Feet",
        ["Handgelenk"] = "Wrist",
        ["Hände"] = "Hands",
        ["Ring 1"] = "Ring 1",
        ["Ring 2"] = "Ring 2",
        ["Schmuck 1"] = "Trinket 1",
        ["Schmuck 2"] = "Trinket 2",
        ["Rücken"] = "Back",
        ["Waffenhand"] = "Main hand",
        ["Nebenhand"] = "Off hand",
        ["Distanz"] = "Ranged",
        ["Anlegen"] = "Put on",
        ["Als Set speichern"] = "Save as a set",
        ["Neu laden"] = "Reload",
        ["Noch keine Ergebnisse"] = "No results yet",
        ["  |cff9499aaSim vom %s, WoWSims %s|r"] = "  |cff9499aaSimmed %s, WoWSims %s|r",
        ["Deine Ausrüstung hat sich geändert: /reload für eine neue Simulation."] = "Your gear has changed: /reload for a new sim.",
        ["Simline rechnet noch (%d von %d)."] = "Still simming (%d of %d).",
        ["Bank noch nicht erfasst: einmal öffnen, dann /reload."] = "Bank not seen yet: open it once, then /reload.",
        ["%d Items kennt WoWSims nicht."] = "%d items are not known to WoWSims.",
        ["  |cfff2b84dgeschätzt, nicht simuliert|r"] = "  |cfff2b84destimated, not simmed|r",
        ["%.0f Bedrohung/s · %.0f Schaden/s erlitten · %.0f Leben"] = "%.0f threat/s · %.0f damage/s taken · %.0f health",
        ["Nach Stat-Gewichten · "] = "By stat weights · ",
        ["Vorlage-Talente · "] = "Preset talents · ",
        ["|cff5cd97aSet ist angelegt|r"] = "|cff5cd97aYou are wearing it|r",
        ["Bei der Sim getragen: "] = "Worn when simmed: ",
        [" (Bedr. %s, Schaden %s, Leben %s)"] = " (threat %s, damage %s, health %s)",
        ["Fast gleich gut: "] = "Nearly as good: ",
        ["Lohnt sich zu holen"] = "Worth getting",
        ["%s\n%s, aus: %s"] = "%s\n%s, from: %s",
        ["Herkunft unbekannt"] = "source unknown",
        ["Simline: im besten Set für "] = "Simline: in the best set for ",
        ["Simline: Upgrade für "] = "Simline: upgrade for ",
        ["Bank einmal öffnen, neu laden, etwa eine Minute warten, nochmal neu laden."] = "Open your bank once, reload, wait about a minute, reload again.",
        ["Bank einmal öffnen, Simline.exe starten, /reload. Wenn es fertig piept, nochmal /reload."] = "Open your bank once, start Simline.exe, /reload. When it beeps, /reload again.",
        ["Im Kampf geht das nicht."] = "Not in combat.",
        ["Set angelegt."] = "Set is on.",
        ["%d Teile fehlen noch. %s"] = "%d pieces are still missing. %s",
        ["Als Ausrüstungsset „%s“ gespeichert."] = "Saved as equipment set \"%s\".",
        [" (Bank)"] = " (bank)",
        ["Deine Simulation sollte fertig sein."] = "Your sim should be done.",
        ["Bank erfasst. Neu laden, dann wird simuliert."] = "Bank noted. Reload to have it simmed.",
        ["Neue Ergebnisse: %d von %d Sets fertig. |cffffffff/simline|r öffnet sie."] = "New results: %d of %d sets are done. |cffffffff/simline|r opens them.",
        [" wird nicht mehr mitgerechnet."] = " is left out from now on.",
        [" zählt wieder mit."] = " counts again.",
        ["Dieser Charakter wird wieder hochgeladen."] = "This character is uploaded again.",
        ["Dieser Charakter wird nicht mehr hochgeladen, ab dem nächsten /reload."] = "This character is no longer uploaded, from the next /reload on.",
        ["/simline öffnet das Fenster. /simline ignore [Item] nimmt ein Item aus der Rechnung, nochmal nimmt es wieder rein. /simline share off lädt diesen Charakter nicht mehr hoch."] = "/simline opens the window. /simline ignore [item] leaves an item out, once more takes it back in. /simline share off stops uploading this character.",
        ["BiS Ausgewogen"] = "BiS balanced",
        ["BiS Offensiv"] = "BiS offensive",
        ["Pre-BiS Ausgewogen"] = "Pre-BiS balanced",
        ["Pre-BiS Offensiv"] = "Pre-BiS offensive",
        ["Vorlage"] = "Preset",
    }) do ns.L[k] = v end
end

local SPEC = {
    prot_balanced = "Prot balanced",
    prot_survival = "Prot survival",
    prot_threat = "Prot threat",
    fury = "Fury",
    fury2h = "Fury two-hand",
    arms = "Arms",
    pprot_balanced = "Protection balanced",
    pprot_survival = "Protection survival",
    pprot_threat = "Protection threat",
    ret = "Retribution",
    ret_shock = "Holy Shock",
    holy_pal = "Holy",
    bm = "Beast Mastery",
    mm = "Marksmanship",
    sv = "Survival",
    sv_weave = "Survival weaving",
    sv_melee = "Survival melee",
    mutilate = "Mutilate",
    combat_sinister_strike = "Combat Sinister Strike",
    combat_venom = "Combat venom",
    combat_backstab = "Combat Backstab",
    subtlety_death_mark = "Subtlety",
    hemo_seal_fate = "Hemorrhage",
    shadow = "Shadow",
    disc = "Discipline",
    holy_priest = "Holy",
    elemental = "Elemental",
    enhancement = "Enhancement",
    resto_sham = "Restoration",
    arcane = "Arcane",
    arcane_fire = "Arcane Fire",
    fire = "Fire",
    ffb = "Frostfire",
    frost_incin = "Frost Incinerate",
    frost_med = "Frost Meditation",
    aff_wrack = "Affliction",
    demo_shadow_brand = "Demonology Shadow",
    demo_fire_brand = "Demonology Fire",
    destro = "Destruction",
    balance = "Balance",
    cat = "Cat",
    bear_balanced = "Bear balanced",
    bear_survival = "Bear survival",
    bear_threat = "Bear threat",
    resto_druid = "Restoration",
}

function ns.SpecName(p) return not german and SPEC[p.key] or p.name or p.key end

local SOURCE = { ["Hergestellt: "] = "Crafted: ", ["Händler: "] = "Vendor: ", ["Ruf: "] = "Reputation: " }

function ns.Source(text)
    text = text or ""
    if german then return text end
    for de, en in pairs(SOURCE) do
        if text:sub(1, #de) == de then return en .. text:sub(#de + 1) end
    end
    return text
end
