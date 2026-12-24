-- Simline: writes down what the character owns, for Simline.exe, which reads the saved file after a /reload.

local _, ns = ...
_G.Simline = ns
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

function ns.Export()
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
    SimlineDB.export[key] = table.concat(out, ";")
    return items
end

-- Whether something was gained, lost or enchanted since the last sim
function ns.IsStale()
    local r = ns.Results()
    local now = SimlineDB.export[(ns.CharKey())]
    return r and r.owned and now and ns.OwnedKey(now) ~= r.owned or false
end

-- What is owned, wherever it is
function ns.OwnedKey(export)
    local list = {}
    for i in (export:match("items=(.*)$") or ""):gmatch("[^,]+") do list[#list + 1] = i:match("^(.*):%w+$") end
    table.sort(list)
    return table.concat(list, ",")
end

function ns.Results()
    local all = SimlineResults
    if type(all) ~= "table" or all.format ~= 1 then return end
    return all.chars[(ns.CharKey())], all.sim
end

local pending
local function Later()
    if pending then return end
    pending = true
    C_Timer.After(1, function()
        pending = false
        ns.Export()
        if ns.Refresh then ns.Refresh() end
    end)
end

local f = CreateFrame("Frame")
f:RegisterEvent("ADDON_LOADED")
f:SetScript("OnEvent", function(_, event, arg)
    if event == "ADDON_LOADED" then
        if arg ~= "Simline" then return end
        SimlineDB = SimlineDB or {}
        SimlineDB.export = SimlineDB.export or {}
        SimlineDB.chars = SimlineDB.chars or {}
        for _, e in ipairs({ "PLAYER_ENTERING_WORLD", "BAG_UPDATE_DELAYED", "PLAYER_EQUIPMENT_CHANGED", "BANKFRAME_OPENED", "BANKFRAME_CLOSED",
            "TRAIT_CONFIG_UPDATED", "ACTIVE_COMBAT_CONFIG_CHANGED", "PLAYER_REGEN_ENABLED", "PLAYER_LOGOUT" }) do
            pcall(f.RegisterEvent, f, e)
        end
    elseif event == "PLAYER_ENTERING_WORLD" then
        local char = ns.Char()
        local r = ns.Results()
        if r and (char.seen ~= r.t or char.seenCount ~= #r.profiles) then
            char.seen, char.seenCount = r.t, #r.profiles
            ns.Print(("Neue Ergebnisse: %d von %d Sets fertig. |cffffffff/simline|r öffnet sie."):format(#r.profiles, r.total))
        end
        Later()
    elseif event == "PLAYER_LOGOUT" then
        pcall(ns.Export)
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
        ns.Print(rest .. (char.ignore[id] and " wird nicht mehr mitgerechnet." or " zählt wieder mit."))
        ns.Export()
    elseif cmd == "" then
        ns.Toggle()
    else
        ns.Print("/simline – Fenster öffnen;  /simline ignore [Item] – Item nicht mitrechnen (nochmal: wieder mitrechnen)")
    end
end
