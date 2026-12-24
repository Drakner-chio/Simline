-- Simline: puts a set on. Outside combat only, and only from the bags.

local _, ns = ...
local L = ns.L

local ORDER = { 16, 17, 18, 1, 2, 3, 15, 5, 9, 10, 6, 7, 8, 11, 12, 13, 14 }
ns.SLOTS = ORDER

function ns.ItemKey(i) return ("%d:%d:%d"):format(i.id, i.e, i.s) end

local function Worn(slot) return (ns.LinkKey(GetInventoryItemLink("player", slot))) end

-- slot -> key; rings and trinkets stay in the slot they are in
function ns.Wanted(set)
    local want = {}
    for slot, i in pairs(set) do want[slot] = ns.ItemKey(i) end
    for _, a in ipairs({ 11, 13 }) do
        local b = a + 1
        if want[a] ~= want[b] and ((want[a] and Worn(b) == want[a] and Worn(a) ~= want[a]) or (want[b] and Worn(a) == want[b] and Worn(b) ~= want[b])) then
            want[a], want[b] = want[b], want[a]
        end
    end
    return want
end

-- slot -> "worn", "bag", "bank" or "gone"
function ns.Status(set)
    local want, bags, bank, out = ns.Wanted(set), {}, {}, {}
    ns.EachItem(false, function(link)
        local k = ns.LinkKey(link)
        if k then bags[k] = (bags[k] or 0) + 1 end
    end)
    for slot = 1, 18 do
        local k = Worn(slot)
        if k and want[slot] ~= k then bags[k] = (bags[k] or 0) + 1 end
    end
    for _, i in ipairs(ns.Char().bank or {}) do
        local k = i:match("^(.*):%w+$")
        bank[k] = true
    end
    for slot, k in pairs(want) do
        if Worn(slot) == k then
            out[slot] = "worn"
        elseif (bags[k] or 0) > 0 then
            out[slot], bags[k] = "bag", bags[k] - 1
        else
            out[slot] = bank[k] and "bank" or "gone"
        end
    end
    return out, want
end

local running

function ns.Equip(set, done)
    if InCombatLockdown() then return ns.Print(L["Im Kampf geht das nicht."]) end
    if running then return end
    local want = ns.Wanted(set)
    local tries = 0
    running = C_Timer.NewTicker(0.25, function()
        tries = tries + 1
        local left, moved = 0, false
        if InCombatLockdown() then tries = 99 end
        if tries <= 40 and not CursorHasItem() then
            for _, slot in ipairs(ORDER) do
                if want[slot] and Worn(slot) ~= want[slot] and not IsInventoryItemLocked(slot) then
                    -- From another slot, if that slot does not need it itself
                    for other = 1, 18 do
                        if not moved and other ~= slot and Worn(other) == want[slot] and want[other] ~= want[slot] and not IsInventoryItemLocked(other) then
                            PickupInventoryItem(other)
                            PickupInventoryItem(slot)
                            moved = true
                        end
                    end
                    if not moved then
                        ns.EachItem(false, function(link, bag, index)
                            if moved or ns.LinkKey(link) ~= want[slot] then return end
                            local info = C_Container.GetContainerItemInfo(bag, index)
                            if info and info.isLocked then return end
                            C_Container.PickupContainerItem(bag, index)
                            PickupInventoryItem(slot)
                            moved = true
                        end)
                    end
                    -- One swap per tick: the client locks what moves.
                    if moved then
                        if CursorHasItem() then ClearCursor() end
                        break
                    end
                end
            end
        end
        for slot, k in pairs(want) do if Worn(slot) ~= k then left = left + 1 end end
        if left == 0 or tries > 40 or (not moved and tries > 12) then
            running:Cancel()
            running = nil
            if left == 0 then
                ns.Print(L["Set angelegt."])
            else
                local st, missing = ns.Status(set), {}
                for slot, s in pairs(st) do
                    if s == "bank" then missing[#missing + 1] = (select(2, C_Item.GetItemInfo(set[slot] and set[slot].id or 0)) or "?") .. L[" (Bank)"] end
                end
                ns.Print((L["%d Teile fehlen noch. %s"]):format(left, table.concat(missing, ", ")))
            end
            if done then done(left == 0) end
        end
    end)
end

-- Keeps the worn gear under the profile's name in the game's own equipment manager.
-- The game allows 16 letters; the fight at the end has to stay, or one set would overwrite the other.
function ns.SaveSet(name, fight)
    if not C_EquipmentSet or InCombatLockdown() then return end
    fight = fight or ""
    name = ("SL " .. name):sub(1, 16 - #fight):gsub("[\194-\244]$", "") .. fight
    local id = C_EquipmentSet.GetEquipmentSetID(name)
    if id then
        C_EquipmentSet.SaveEquipmentSet(id)
    else
        C_EquipmentSet.CreateEquipmentSet(name, 132341)
    end
    ns.Print((L["Als Ausrüstungsset „%s“ gespeichert."]):format(name))
end
