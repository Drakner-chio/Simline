-- Simline: which buffs the group brings, once for dungeons and once for raids. The keys are those of tool/buffs.go.

local _, ns = ...

-- usual = what somebody of the class normally brings: ticked by a click on the class and by "from my group"
ns.BUFFS = {
    { class = "PRIEST", { key = "fort", name = "Seelenstärke", usual = true }, { key = "spirit", name = "Göttlicher Willen" } },
    { class = "MAGE", { key = "ai", name = "Arkane Intelligenz", usual = true } },
    { class = "DRUID", { key = "motw", name = "Mal der Wildnis", usual = true }, { key = "lotp", name = "Rudelführer" }, { key = "moonkin", name = "Moonkin-Aura" },
        { key = "faerie", name = "Feenfeuer*", usual = true } },
    { class = "PALADIN", { key = "kings", name = "Segen der Könige", usual = true }, { key = "might", name = "Segen der Macht" }, { key = "wisdom", name = "Segen der Weisheit" },
        { key = "jow", name = "Richturteil Weisheit*" } },
    { class = "SHAMAN", { key = "soe", name = "Stärke der Erde", usual = true }, { key = "wf", name = "Windzorn", usual = true }, { key = "goa", name = "Anmut der Lüfte" },
        { key = "mana", name = "Manaquelle" } },
    { class = "WARRIOR", { key = "shout", name = "Schlachtruf", usual = true }, { key = "sunder", name = "Rüstung zerreißen*", usual = true }, { key = "demo", name = "Demoralisierungsruf" } },
    { class = "ROGUE", { key = "expose", name = "Rüstung schwächen*" } },
    { class = "HUNTER", { key = "trueshot", name = "Volltreffer-Aura" }, { key = "mark", name = "Mal des Jägers*" } },
    { class = "WARLOCK", { key = "coe", name = "Fluch der Elemente*" }, { key = "cor", name = "Fluch Tollkühnheit*", usual = true }, { key = "pact", name = "Blutpakt" } },
    { class = "SELF", { key = "food", name = "Essen" }, { key = "oil", name = "Waffenöl / -stein" }, { key = "flask", name = "Fläschchen" }, { key = "elixir", name = "Elixiere & Rollen" },
        { key = "potion", name = "Tränke & Bomben" } },
}

-- What the class itself brings into a dungeon. Its own shouts and curses are part of the rotation already.
local OWN = { PRIEST = { "fort", "spirit" }, MAGE = { "ai" }, DRUID = { "motw", "faerie" }, PALADIN = { "kings" }, SHAMAN = { "soe", "wf" } }
-- The raid presets of WoWSims come without these.
local NOT_IN_RAIDS = { trueshot = true, mark = true, demo = true, pact = true }

local function Default(where)
    local set = {}
    if where == "raid" then
        for _, g in ipairs(ns.BUFFS) do for _, b in ipairs(g) do set[b.key] = not NOT_IN_RAIDS[b.key] or nil end end
        return set
    end
    local class = select(2, UnitClass("player"))
    set.fort, set.food, set.oil = true, true, true
    set.sunder = class ~= "WARRIOR" or nil
    for _, k in ipairs(OWN[class] or {}) do set[k] = true end
    return set
end

-- where = "raid" or "group"
function ns.Buffs(where)
    local char = ns.Char()
    return char.buffs and char.buffs[where] or Default(where), char.buffs and char.buffs[where] ~= nil
end

local function Own(where)
    local char, set = ns.Char(), {}
    for k in pairs((ns.Buffs(where))) do set[k] = true end
    char.buffs = char.buffs or {}
    char.buffs[where] = set
    return set
end

function ns.SetBuff(where, key, on) Own(where)[key] = on or nil end

function ns.ResetBuffs(where)
    local char = ns.Char()
    if char.buffs then char.buffs[where] = nil end
end

function ns.HasClass(where, group)
    local set = ns.Buffs(where)
    for _, b in ipairs(group) do if set[b.key] then return true end end
    return false
end

-- A class comes with what it usually brings, or goes with everything.
function ns.SetClass(where, group, on)
    local set, any = Own(where), false
    for _, b in ipairs(group) do
        set[b.key] = on and b.usual or nil
        any = any or set[b.key]
    end
    if on and not any then for _, b in ipairs(group) do set[b.key] = true end end
end

-- Ticks the classes of the group the player is in; food and the like stay as they are. Says whether there is a group.
function ns.BuffsFromGroup(where)
    if not IsInGroup() then return false end
    local raid, count, own = IsInRaid(), {}, select(2, UnitClass("player"))
    for i = 1, raid and 40 or 4 do
        local unit = (raid and "raid" or "party") .. i
        if UnitExists(unit) and not UnitIsUnit(unit, "player") then
            local class = select(2, UnitClass(unit))
            if class then count[class] = (count[class] or 0) + 1 end
        end
    end
    for _, g in ipairs(ns.BUFFS) do
        if g.class ~= "SELF" then
            local n = count[g.class] or 0
            ns.SetClass(where, g, false)
            for _, b in ipairs(g) do if n > 0 and b.usual then ns.SetBuff(where, b.key, true) end end
            -- One paladin gives one blessing, and a rogue or hunter alone nothing that is sure.
            if g.class == "PALADIN" and n + (own == "PALADIN" and 1 or 0) > 1 then
                ns.SetBuff(where, "might", true)
                if n > 2 then ns.SetBuff(where, "wisdom", true) end
            end
        end
    end
    for _, k in ipairs(OWN[own] or {}) do ns.SetBuff(where, k, true) end
    return true
end

-- For the job: the raid only when it was changed, for dungeons always.
function ns.BuffList(where)
    local set, changed = ns.Buffs(where)
    if where == "raid" and not changed then return "" end
    local out = {}
    for _, g in ipairs(ns.BUFFS) do for _, b in ipairs(g) do if set[b.key] then out[#out + 1] = b.key end end end
    return #out > 0 and table.concat(out, ",") or "none"
end
