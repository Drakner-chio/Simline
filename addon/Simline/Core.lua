-- Simline: writes down what the character owns, when asked to sim. A program on the PC reads the saved file after a /reload.

local _, ns = ...
_G.Simline = ns
local L = ns.L
-- Taken now: a leftover SimlineData folder of an older version loads later and would put old results over these.
local results = SimlineResults
ns.PREFIX = "|cff4fc3f7Simline|r "

local GetInfo = C_Item and C_Item.GetItemInfo or GetItemInfo
local GetInstant = C_Item and C_Item.GetItemInfoInstant or GetItemInfoInstant

function ns.Print(text) print(ns.PREFIX .. text) end

-- "id:enchant:suffix" of a link
function ns.LinkKey(link)
    local s = link and link:match("item:([%-%d:]*)")
    if not s then return end
    local f = { strsplit(":", s) }
    local id = tonumber(f[1])
    if not id then return end
    return ("%d:%d:%d"):format(id, tonumber(f[2]) or 0, tonumber(f[7]) or 0), id
end

local GEAR = {}
for loc in ("HEAD NECK SHOULDER CLOAK CHEST ROBE WRIST HAND WAIST LEGS FEET FINGER TRINKET WEAPON SHIELD 2HWEAPON WEAPONMAINHAND WEAPONOFFHAND RANGED RANGEDRIGHT THROWN HOLDABLE RELIC"):gmatch("%S+") do
    GEAR["INVTYPE_" .. loc] = true
end

local function Useful(link, id)
    local _, _, _, loc = GetInstant(id)
    if not GEAR[loc or ""] then return false end
    local _, _, quality = GetInfo(link)
    -- Low levels still wear white things.
    return not quality or quality >= (UnitLevel("player") < 60 and 1 or 2)
end

function ns.CharKey()
    local name, second = UnitFullName("player")
    local realm = GetNormalizedRealmName and GetNormalizedRealmName() or GetRealmName() or ""
    if second and second ~= "" and second ~= realm then name = name .. " " .. second end
    return name .. "-" .. realm, name
end

function ns.Char()
    local key = ns.CharKey()
    local db = SimlineDB
    local char = db.chars[key] or { talents = {}, ignore = {} }
    db.chars[key] = char
    -- 0.1 kept the warrior's trees by name
    for i, old in ipairs({ "arms", "fury", "prot" }) do
        if char.talents[old] then char.talents[i], char.talents[old] = char.talents[i] or char.talents[old], nil end
    end
    return char, key
end

-- fn(link, bag, slot) for every item in the bags or in the opened bank
function ns.EachItem(bank, fn)
    local bags = {}
    if bank then
        for name, id in pairs(Enum.BagIndex) do
            if name == "Bank" or name:find("^BankBag_") or name:find("^CharacterBankTab_") then bags[#bags + 1] = id end
        end
        table.sort(bags)
    else
        for id = 0, NUM_BAG_SLOTS do bags[#bags + 1] = id end
    end
    for _, bag in ipairs(bags) do
        for slot = 1, C_Container.GetContainerNumSlots(bag) or 0 do
            local link = C_Container.GetContainerItemLink(bag, slot)
            if link then fn(link, bag, slot) end
        end
    end
end

local bankOpen = false

local function Collect(where, bank, out, ignore)
    ns.EachItem(bank, function(link)
        local key, id = ns.LinkKey(link)
        if key and not ignore[id] and Useful(link, id) then out[#out + 1] = key .. ":" .. where end
    end)
end

local PROFESSIONS = { [164] = "Blacksmithing", [165] = "Leatherworking", [171] = "Alchemy", [182] = "Herbalism", [186] = "Mining", [197] = "Tailoring",
    [202] = "Engineering", [333] = "Enchanting", [393] = "Skinning", [773] = "Inscription" }

local function Race()
    local shown, file = UnitRace("player")
    if ((file or "") .. (shown or "")):lower():find("skyborne") then
        return UnitFactionGroup("player") == "Horde" and "WindshaperSkyborne" or "HighOrderSkyborne"
    end
    return file == "Scourge" and "Undead" or file or ""
end

-- The specs of this class that make sense at this level: below 60 there are only estimates, and those know no goals.
function ns.Specs()
    local out = {}
    for _, p in ipairs(ns.SPECS[select(2, UnitClass("player"))] or {}) do
        if not p.goal or UnitLevel("player") >= 60 then out[#out + 1] = p end
    end
    return out
end

-- What to sim is remembered per character; at first everything is ticked.
function ns.IsTicked(key) return (ns.Char().off or {})[key] ~= true end
function ns.Tick(key, on)
    local char = ns.Char()
    char.off = char.off or {}
    char.off[key] = not on or nil
end

function ns.Ticked()
    local specs, fights = {}, {}
    for _, p in ipairs(ns.Specs()) do if ns.IsTicked(p.key) then specs[#specs + 1] = p.key end end
    for _, k in ipairs({ "raid", "boss", "pack" }) do if ns.IsTicked(k) then fights[#fights + 1] = k end end
    return specs, fights
end

-- What the character is and has right now, as text. Only ns.Request hands it on.
local now
function ns.Snapshot()
    local char, key = ns.Char()
    local _, name = ns.CharKey()
    local items = {}
    for slot = 1, 18 do
        local link = slot ~= 4 and GetInventoryItemLink("player", slot)
        local k = link and ns.LinkKey(link)
        if k then items[#items + 1] = k .. ":e" .. slot end
    end
    -- Nothing worn: the client has not loaded the character yet or already let go of it.
    if #items == 0 then return end
    local loose = {}
    Collect("b", false, loose, char.ignore)
    if bankOpen then
        char.bank = {}
        Collect("k", true, char.bank, char.ignore)
    end
    for _, i in ipairs(char.bank or {}) do
        if not char.ignore[tonumber(i:match("^%d+"))] then loose[#loose + 1] = i end
    end
    -- Sorted, so moving things around in the bags is no reason to sim again.
    table.sort(loose)
    for _, i in ipairs(loose) do items[#items + 1] = i end

    local talents, tree = ns.Talents()
    if talents then char.talents[tree], char.active = talents, tree end
    local profs = {}
    for _, index in pairs({ GetProfessions() }) do
        local line = select(7, GetProfessionInfo(index))
        if PROFESSIONS[line or 0] and #profs < 2 then profs[#profs + 1] = PROFESSIONS[line] end
    end
    table.sort(profs)
    local out = { "SIMLINE1", "key=" .. key, "name=" .. name, "class=" .. select(2, UnitClass("player")), "race=" .. Race(),
        "level=" .. UnitLevel("player"), "prof=" .. table.concat(profs, ","), "active=" .. (char.active or "") }
    for t = 1, 3 do
        if char.talents[t] then out[#out + 1] = "tal." .. t .. "=" .. char.talents[t] end
    end
    out[#out + 1] = "bank=" .. (char.bank and 1 or 0)
    out[#out + 1] = "t=" .. time()
    out[#out + 1] = "items=" .. table.concat(items, ",")
    now = table.concat(out, ";")
    return now
end

-- Icon and quality of the items owned and of those the last results speak of, for the history on the site: "id:icon:quality,…"
local function Icons(export)
    local seen, out = {}, {}
    local function Add(id)
        id = tonumber(id)
        if not id or seen[id] or #out >= 400 then return end
        seen[id] = true
        local icon, quality = C_Item.GetItemIconByID(id), C_Item.GetItemQualityByID and C_Item.GetItemQualityByID(id)
        if type(icon) == "number" and icon > 0 then out[#out + 1] = id .. ":" .. icon .. ":" .. (quality or "") end
    end
    for id in ns.OwnedKey(export):gmatch("(%d+):%d+:%-?%d+") do Add(id) end
    local function Look(p)
        for _, u in ipairs(p.upgrades or {}) do Add(u.id) end
        for _, s in ipairs(p.setups or {}) do for _, i in ipairs(s.items or {}) do Add(i.id) end end
    end
    local r = ns.Results()
    for _, p in ipairs(r and r.profiles or {}) do
        Look(p)
        for _, d in pairs(p.scenes or {}) do Look(d) end
    end
    return table.concat(out, ",")
end

-- Writes the job down for the program on the PC, which sees it as soon as the interface was reloaded.
-- Asks first; the button that says yes reloads right after this ran.
function ns.Request(confirmed)
    local char, key = ns.Char()
    local specs, fights = ns.Ticked()
    if #specs == 0 or #fights == 0 then return ns.Print(L["Setz erst ein Häkchen bei einer Skillung und einem Kampf."]) end
    if char.share == false and ns.HasApp() then return ns.Print(L["Dieser Charakter ist vom Hochladen ausgenommen: /simline share on"]) end
    if not confirmed then
        return ns.Confirm(L["Jetzt simulieren? Skillungen: %d, Kämpfe: %d"]:format(#specs, #fights), function() ns.Request(true) end)
    end
    local text = ns.Snapshot()
    if not text then return end
    local want, fight = table.concat(specs, ","), table.concat(fights, ",")
    -- Tanks take about three times as long: threat and survival are simmed one after the other.
    local units = 0
    for _, k in ipairs(specs) do units = units + ((k:find("_balanced$") or k:find("_survival$") or k:find("_threat$")) and 3 or 1) end
    local rb, db = ns.BuffList("raid"), ns.BuffList("group")
    -- v goes up when the sim can do something new, or it would answer with what it found before.
    -- n makes every click a new text, so a sim that failed is tried again.
    SimlineDB.export[key] = text:gsub(";items=", function() return (";n=%d;v=2;want=%s;fights=%s;rb=%s;db=%s;ic=%s;items="):format(time(), want, fight, rb, db, Icons(text)) end, 1)
    char.asked, char.reminders = { owned = ns.OwnedKey(text), want = table.concat({ want, fight, rb, db }, "|"), count = units * #fights, at = time() }, 0
end

-- Whether the last click has no result yet
function ns.IsPending()
    local asked, r = ns.Char().asked, ns.Results()
    if not asked then return false end
    return not (r and r.owned == asked.owned and r.want == asked.want and #r.profiles >= (r.total or 0))
end

-- Whether something was gained, lost or enchanted since the last sim
function ns.IsStale()
    local r = ns.Results()
    return r and r.owned and now and ns.OwnedKey(now) ~= r.owned or false
end

-- What is owned, wherever it is
function ns.OwnedKey(export)
    local list = {}
    for i in (export:match("items=(.*)$") or ""):gmatch("[^,]+") do list[#list + 1] = i:match("^(.*):%w+$") end
    table.sort(list)
    return table.concat(list, ",")
end

-- The site sends sets as a list with slots, Simline.exe as slot -> item. Here it is always slot -> item.
local function Normal(char)
    local function Fix(p)
        local first = p.set and p.set[1]
        if first and first.slot then
            local set = {}
            for _, i in ipairs(p.set) do set[i.slot] = i end
            p.set = set
        end
        for _, u in ipairs(p.upgrades or {}) do u.src = ns.Source(u.src) end
        for _, s in ipairs(p.setups or {}) do for _, i in ipairs(s.items) do i.src = ns.Source(i.src) end end
        for _, l in ipairs(p.lists or {}) do l.name = L[l.name] end
    end
    for _, p in ipairs(char.profiles or {}) do
        Fix(p)
        p.name = ns.SpecName(p)
        for _, d in pairs(p.scenes or {}) do Fix(d) end
    end
    char.profiles, char.normal = char.profiles or {}, true
    return char
end

function ns.Results()
    if type(results) ~= "table" or results.format ~= 1 then return end
    local r = results.chars and results.chars[(ns.CharKey())]
    if not r then return end
    return r.normal and r or Normal(r), r.sim or results.sim
end

-- Whether the companion app brings the results: then a second /reload is all there is to do.
function ns.HasApp() return type(results) == "table" and results.app == true end

-- When the results should be there: more gear, specs and fights take longer.
local PACE = 0.35 -- seconds per item, spec and fight, until a sim told how long it really took
local function Work(owned, count)
    local _, items = owned:gsub(",", "")
    return (items + 40) * count
end

-- When the sim of the last click is probably done. Rather a little late: too early means one reload for nothing.
function ns.DoneAt()
    local asked = ns.Char().asked
    asked.at = asked.at or time()
    return asked.at + 60 + Work(asked.owned, asked.count) * (SimlineDB.pace or PACE) * 1.15
end

function ns.WaitText()
    if not ns.HasApp() then return L["Wird simuliert, wenn Simline.exe läuft. Wenn es fertig piept, neu laden."] end
    local at = ns.DoneAt()
    if at < time() then return L["Wird simuliert. Danach einmal neu laden."] end
    return L["Wird simuliert, fertig gegen %s Uhr. Danach einmal neu laden."]:format(date("%H:%M", at))
end

-- Learns from a finished sim how fast the computer is.
local function Learn()
    local asked, r = ns.Char().asked, ns.Results()
    if not asked or asked.learned or ns.IsPending() or not r.took then return end
    asked.learned = true
    if r.took > 0 then SimlineDB.pace = math.min(2, math.max(0.02, r.took / Work(asked.owned, asked.count))) end
end

-- One hint on the screen per click. Whoever reloads later and is still too early reads it in the chat.
local function RemindLater()
    local char = ns.Char()
    if not ns.HasApp() or not ns.IsPending() then return end
    if (char.reminders or 0) > 0 then
        ns.Print(ns.WaitText())
        return
    end
    C_Timer.After(math.max(20, ns.DoneAt() - time()), function()
        if (char.reminders or 0) > 0 then return end
        char.reminders = 1
        ns.Offer(L["Deine Simulation sollte fertig sein."])
    end)
end

local pending
local function Later()
    if pending then return end
    pending = true
    C_Timer.After(1, function()
        pending = false
        ns.Snapshot()
        if ns.Refresh then ns.Refresh() end
    end)
end

local started
local f = CreateFrame("Frame")
f:RegisterEvent("ADDON_LOADED")
f:SetScript("OnEvent", function(_, event, arg)
    if event == "ADDON_LOADED" then
        if arg ~= "Simline" then return end
        SimlineDB = SimlineDB or {}
        SimlineDB.export = SimlineDB.export or {}
        SimlineDB.chars = SimlineDB.chars or {}
        ns.UpdateMinimap()
        for _, e in ipairs({ "PLAYER_ENTERING_WORLD", "BAG_UPDATE_DELAYED", "PLAYER_EQUIPMENT_CHANGED", "BANKFRAME_OPENED", "BANKFRAME_CLOSED",
            "TRAIT_CONFIG_UPDATED", "ACTIVE_COMBAT_CONFIG_CHANGED", "PLAYER_REGEN_ENABLED" }) do
            pcall(f.RegisterEvent, f, e)
        end
    elseif event == "PLAYER_ENTERING_WORLD" then
        local char = ns.Char()
        local r = ns.Results()
        if r and (char.seen ~= r.t or char.seenCount ~= #r.profiles) then
            char.seen, char.seenCount = r.t, #r.profiles
            ns.Print((L["Neue Ergebnisse: %d von %d Sets fertig. |cffffffff/simline|r öffnet sie."]):format(#r.profiles, r.total))
        end
        Later()
        if not started then
            started = true
            Learn()
            RemindLater()
        end
    elseif event == "BANKFRAME_CLOSED" then
        bankOpen = false
    else
        if event == "BANKFRAME_OPENED" then bankOpen = true end
        Later()
    end
end)

SLASH_SIMLINE1 = "/simline"
SLASH_SIMLINE2 = "/siml"
SlashCmdList.SIMLINE = function(msg)
    local cmd, rest = (msg or ""):match("^(%S*)%s*(.-)$")
    local char = ns.Char()
    local _, id = ns.LinkKey(rest)
    if cmd == "ignore" and id then
        char.ignore[id] = not char.ignore[id] or nil
        ns.Print(rest .. (char.ignore[id] and L[" wird nicht mehr mitgerechnet."] or L[" zählt wieder mit."]))
        ns.Snapshot()
        ns.Refresh()
    elseif cmd == "share" and (rest == "on" or rest == "off") then
        char.share = rest == "on"
        ns.Print(char.share and L["Dieser Charakter wird wieder hochgeladen."] or L["Dieser Charakter wird nicht mehr hochgeladen, ab dem nächsten /reload."])
    elseif cmd == "minimap" then
        SimlineDB.noMinimap = not SimlineDB.noMinimap or nil
        ns.UpdateMinimap()
    elseif cmd == "" then
        ns.Toggle()
    else
        ns.Print(L["/simline öffnet das Fenster. /simline ignore [Item] nimmt ein Item aus der Rechnung, nochmal nimmt es wieder rein. /simline share off lädt diesen Charakter nicht mehr hoch. /simline minimap blendet den Minimap-Knopf ein oder aus."])
    end
end
