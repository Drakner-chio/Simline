-- Simline: the window. Specs on the left, the best set in the middle, what is worth getting on the right.

local _, ns = ...
local L = ns.L

local C = {
    win = { 0.051, 0.056, 0.067, 0.97 }, head = { 0.035, 0.039, 0.047, 1 }, card = { 0.078, 0.084, 0.098, 1 },
    line = { 0.14, 0.15, 0.17, 1 }, edge = { 0.19, 0.20, 0.23, 1 }, btn = { 0.12, 0.13, 0.15, 1 }, btnHi = { 0.17, 0.18, 0.21, 1 },
    accent = { 0.31, 0.765, 0.969, 1 }, text = { 0.93, 0.94, 0.96 }, muted = { 0.58, 0.61, 0.67 },
}
local STATUS = { worn = "|cff5cd97a" .. L["angelegt"] .. "|r", bag = "|cfff2b84d" .. L["Tasche"] .. "|r", bank = "|cfff2b84d" .. L["Bank"] .. "|r", gone = "|cffdb5c5c" .. L["fehlt"] .. "|r" }
local SLOTNAME = { "Kopf", "Hals", "Schulter", nil, "Brust", "Taille", "Beine", "Füße", "Handgelenk", "Hände", "Ring 1", "Ring 2", "Schmuck 1", "Schmuck 2",
    "Rücken", "Waffenhand", "Nebenhand", "Distanz" }
for k, v in pairs(SLOTNAME) do SLOTNAME[k] = L[v] end
local LIST = { 1, 2, 3, 15, 5, 9, 10, 6, 7, 8, 11, 12, 13, 14, 16, 17, 18 }

-- The fights: what the results call them, and what the buttons say
local SCENES = { { key = "raid", name = "Raid-Boss" }, { key = "boss", name = "Dungeon-Boss" }, { key = "pack", name = "Dungeon-Cleave" } }

local win, current

local function Fill(f, c)
    local t = f:CreateTexture(nil, "BACKGROUND")
    t:SetAllPoints()
    t:SetColorTexture(unpack(c))
    return t
end

local function Text(parent, size, color)
    local fs = parent:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
    fs:SetFont("Fonts\\ARIALN.TTF", size or 13, "")
    fs:SetTextColor(unpack(color or C.text))
    fs:SetJustifyH("LEFT")
    fs:SetWordWrap(false)
    return fs
end

local function Button(parent, text, w, h, click)
    local b = CreateFrame("Button", nil, parent)
    b:SetSize(w, h)
    b.bg = Fill(b, C.btn)
    b.label = Text(b, 13)
    b.label:SetPoint("CENTER")
    b.label:SetText(text)
    b:SetScript("OnEnter", function() if not b.on then b.bg:SetColorTexture(unpack(C.btnHi)) end end)
    b:SetScript("OnLeave", function() if not b.on then b.bg:SetColorTexture(unpack(C.btn)) end end)
    b:SetScript("OnClick", click)
    function b:SetOn(on)
        self.on = on
        self.bg:SetColorTexture(unpack(on and C.accent or C.btn))
        self.label:SetTextColor(unpack(on and { 0.04, 0.05, 0.05 } or C.text))
    end
    return b
end

-- One line with an item: its tooltip on hover, its link on shift-click
local function Signed(v, unit) return ("%s%.1f%s"):format(v >= 0 and "+" or "−", math.abs(v), unit or " %") end

-- The game's own name of an armor set, else the English one
function ns.SetName(s)
    local get = C_Item.GetItemSetInfo or GetItemSetInfo
    return get and get(s.id) or s.name
end

local function Row(parent, width)
    local r = CreateFrame("Button", nil, parent)
    r:SetSize(width, 21)
    r.icon = r:CreateTexture(nil, "ARTWORK")
    r.icon:SetSize(18, 18)
    r.icon:SetPoint("LEFT", 4, 0)
    r.right = Text(r, 12)
    r.right:SetPoint("RIGHT", -6, 0)
    r.right:SetJustifyH("RIGHT")
    r.text = Text(r, 13)
    r.text:SetPoint("LEFT", r.icon, "RIGHT", 6, 0)
    r.text:SetPoint("RIGHT", r.right, "LEFT", -6, 0)
    r:SetScript("OnEnter", function(self)
        if not self.link then return end
        GameTooltip:SetOwner(self, "ANCHOR_RIGHT")
        if self.set then
            local s = self.set
            GameTooltip:AddLine(ns.SetName(s), 1, 0.82, 0)
            GameTooltip:AddLine((L["Mit %d Teilen: %s. Dir fehlen:"]):format(s.n, Signed(s.gain)), 0.93, 0.94, 0.96, true)
            for _, i in ipairs(s.items) do
                GameTooltip:AddLine("• " .. (C_Item.GetItemInfo(i.id) or ("Item " .. i.id)), 0.31, 0.765, 0.969)
                GameTooltip:AddLine("   " .. (i.src ~= "" and i.src or L["Herkunft unbekannt"]), 0.58, 0.61, 0.67, true)
            end
            GameTooltip:Show()
            return
        end
        GameTooltip:SetHyperlink(self.link)
        if self.note then GameTooltip:AddLine(self.note, 0.31, 0.765, 0.969, true) end
        GameTooltip:Show()
    end)
    r:SetScript("OnLeave", function() GameTooltip:Hide() end)
    r:SetScript("OnClick", function(self)
        if self.link and IsShiftKeyDown() then
            local _, link = C_Item.GetItemInfo(self.link)
            if link then ChatEdit_InsertLink(link) end
        end
    end)
    function r:SetItem(id, enchant, suffix)
        self.set = nil
        self.link = ("item:%d:%d:0:0:0:0:%d"):format(id, enchant or 0, suffix or 0)
        self.icon:SetTexture(C_Item.GetItemIconByID(id) or 134400)
        local name, _, quality = C_Item.GetItemInfo(id)
        if not name then C_Item.RequestLoadItemDataByID(id) end
        local color = ITEM_QUALITY_COLORS and ITEM_QUALITY_COLORS[quality or 1]
        return (color and color.hex or "|cffffffff") .. (name or ("Item " .. id)) .. "|r"
    end
    return r
end

-- The game blocks a reload that comes from an addon, even after a click. So while the mouse is over one of our reload
-- buttons, a button of the game's own secure kind lies exactly on top and runs /reload itself. It belongs to no frame
-- of ours, because our window could not be opened or closed in combat otherwise.
local cover, covered
local function Uncover()
    if cover and not InCombatLockdown() then cover:Hide() end
    if covered then covered:SetOn(covered.on) end
    covered = nil
end

local function Cover(b)
    if InCombatLockdown() then return end
    if not cover then
        cover = CreateFrame("Button", "SimlineReloadButton", UIParent, "SecureActionButtonTemplate")
        cover:SetFrameStrata("TOOLTIP")
        cover:RegisterForClicks("LeftButtonUp")
        cover:SetAttribute("useOnKeyDown", false)
        cover:SetAttribute("type", "macro")
        cover:SetAttribute("macrotext", "/reload")
        cover:SetScript("PreClick", function() if covered and covered.before then covered.before() end end)
        cover:SetScript("OnLeave", Uncover)
        cover:SetScript("OnEvent", function(self) self:Hide() end) -- the last moment before combat locks it
        cover:RegisterEvent("PLAYER_REGEN_DISABLED")
    end
    local scale = b:GetEffectiveScale() / cover:GetEffectiveScale()
    cover:ClearAllPoints()
    cover:SetPoint("BOTTOMLEFT", UIParent, "BOTTOMLEFT", b:GetLeft() * scale, b:GetBottom() * scale)
    cover:SetSize(b:GetWidth() * scale, b:GetHeight() * scale)
    covered = b
    cover:Show()
    if not b.on then b.bg:SetColorTexture(unpack(C.btnHi)) end
end

-- before = what has to happen ahead of the reload
local function ReloadButton(parent, text, w, h, before)
    local b
    b = Button(parent, text, w, h, function()
        -- Only without the cover: in combat, or clicked by something else than the mouse.
        if b.before then b.before() end
        ns.Print(L["Hier darf das Addon nicht selbst neu laden. Tipp bitte /reload ein."])
    end)
    b.before = before
    b:HookScript("OnEnter", Cover)
    b:HookScript("OnHide", function() if covered == b then Uncover() end end)
    return b
end

local function Check(parent, key)
    local b = CreateFrame("CheckButton", nil, parent, "UICheckButtonTemplate")
    b:SetSize(24, 24)
    b:SetScript("OnClick", function(self) ns.Tick(self.key, self:GetChecked() and true or false); ns.Refresh() end)
    b.key = key
    return b
end

local function Build()
    win = CreateFrame("Frame", "SimlineWindow", UIParent)
    win:SetSize(920, 520)
    win:SetPoint("CENTER")
    win:SetFrameStrata("HIGH")
    win:SetClampedToScreen(true)
    win:SetMovable(true)
    win:EnableMouse(true)
    Fill(win, C.edge)
    local body = CreateFrame("Frame", nil, win)
    body:SetPoint("TOPLEFT", 1, -1)
    body:SetPoint("BOTTOMRIGHT", -1, 1)
    Fill(body, C.win)
    local head = CreateFrame("Frame", nil, body)
    head:SetPoint("TOPLEFT")
    head:SetPoint("TOPRIGHT")
    head:SetHeight(30)
    Fill(head, C.head)
    head:EnableMouse(true)
    head:RegisterForDrag("LeftButton")
    head:SetScript("OnDragStart", function() win:StartMoving() end)
    head:SetScript("OnDragStop", function() win:StopMovingOrSizing() end)
    win.title = Text(head, 14)
    win.title:SetPoint("LEFT", 12, 0)
    local close = Button(head, "×", 30, 30, function() win:Hide() end)
    close:SetPoint("RIGHT")

    win.scenes = {}
    local right = close
    for i = 3, 1, -1 do
        local s = SCENES[i]
        local b = Button(head, L[s.name], 124, 24, function() SimlineDB.scene = s.key; ns.Refresh() end)
        b:SetPoint("RIGHT", right, "LEFT", i == 3 and -10 or -6, 0)
        b.key, right = s.key, b
        win.scenes[i] = b
    end

    win.left = CreateFrame("Frame", nil, body)
    win.left:SetPoint("TOPLEFT", 0, -30)
    win.left:SetPoint("BOTTOMLEFT")
    win.left:SetWidth(185)
    Fill(win.left, C.card)
    win.tabs = {}
    win.go = Button(win.left, L["Simulieren"], 169, 30, function() ns.Request() end)
    win.go:SetPoint("BOTTOMLEFT", 8, 12)
    win.go:SetOn(true)
    win.fights = {}
    for i, s in ipairs(SCENES) do
        local b = Check(win.left, s.key)
        b:SetPoint("BOTTOMLEFT", 6, 48 + (3 - i) * 24)
        local label = Text(win.left, 13)
        label:SetPoint("LEFT", b, "RIGHT", 4, 0)
        label:SetText(L[s.name])
        win.fights[i] = b
    end
    win.goTitle = Text(win.left, 12, C.muted)
    win.goTitle:SetPoint("BOTTOMLEFT", 10, 126)
    win.goTitle:SetText(L["Diese Kämpfe simulieren:"])
    win.buffs = Button(win.left, L["Buffs & Gruppe"], 169, 26, function() ns.ToggleBuffs() end)
    win.buffs:SetPoint("BOTTOMLEFT", 8, 148)

    win.summary = Text(body, 14)
    win.summary:SetPoint("TOPLEFT", 200, -42)
    win.detail = Text(body, 12, C.muted)
    win.detail:SetPoint("TOPLEFT", 200, -62)
    win.rows = {}
    for i = 1, #LIST do
        local r = Row(body, 380)
        r:SetPoint("TOPLEFT", 196, -84 - (i - 1) * 21)
        win.rows[i] = r
    end
    win.equip = Button(body, L["Anlegen"], 130, 26, function() ns.Equip(current.set, ns.Refresh) end)
    win.equip:SetPoint("BOTTOMLEFT", 200, 12)
    win.equip:SetOn(true)
    win.save = Button(body, L["Als Set speichern"], 150, 26, function() ns.SaveSet(current.name, current.scene == "boss" and " Boss" or current.scene == "pack" and " Clv") end)
    win.save:SetPoint("LEFT", win.equip, "RIGHT", 8, 0)

    win.reload = ReloadButton(body, L["Neu laden"], 110, 26)
    win.reload:SetPoint("BOTTOMRIGHT", -14, 12)

    win.upTitle = Text(body, 14)
    win.upTitle:SetPoint("TOPLEFT", 600, -42)
    win.upLists = Text(body, 12, C.muted)
    win.upLists:SetPoint("TOPLEFT", 600, -62)
    win.upLists:SetWidth(305)
    win.upLists:SetWordWrap(true)
    win.ups = {}
    for i = 1, 15 do
        local r = Row(body, 312)
        r:SetPoint("TOPLEFT", 596, -96 - (i - 1) * 21)
        win.ups[i] = r
    end
    win.note = Text(body, 12, { 0.95, 0.72, 0.30 })
    win.note:SetPoint("BOTTOMLEFT", 600, 12)
    win.note:SetWidth(185)
    win.note:SetWordWrap(true)
    win:RegisterEvent("GET_ITEM_INFO_RECEIVED")
    win:SetScript("OnEvent", function()
        if win.waiting then return end
        win.waiting = true
        C_Timer.After(0.3, function() win.waiting = false; ns.Refresh() end)
    end)
    tinsert(UISpecialFrames, "SimlineWindow")
    win:Hide()
end

local function Clear()
    for _, r in ipairs(win.rows) do r:Hide() end
    for _, r in ipairs(win.ups) do r:Hide() end
    win.detail:SetText("")
    win.upTitle:SetText("")
    win.upLists:SetText("")
    win.equip:Hide()
    for _, b in ipairs(win.scenes) do b:Hide() end
    win.save:Hide()
    win.reload:Hide()
end

function ns.Refresh()
    if not win or not win:IsShown() then return end
    local r, sim = ns.Results()
    win.title:SetText("|cff4fc3f7Simline|r" .. (r and (L["  |cff9499aaSim vom %s, WoWSims %s|r"]):format(date("%d.%m. %H:%M", r.t), sim or "") or ""))
    Clear()
    -- Every spec of the class with its tick, simmed or not
    local byKey, specs, pick = {}, ns.Specs(), SimlineDB.pick
    for _, p in ipairs(r and r.profiles or {}) do byKey[p.key] = p end
    local known, first
    for _, s in ipairs(specs) do
        known = known or s.key == pick
        first = first or (byKey[s.key] and s.key)
    end
    if not known then pick = first or (specs[1] and specs[1].key) end
    for i, s in ipairs(specs) do
        local tab = win.tabs[i]
        if not tab then
            tab = Button(win.left, "", 143, 28, function(self) SimlineDB.pick = self.key; ns.Refresh() end)
            tab:SetPoint("TOPLEFT", 34, -8 - (i - 1) * 32)
            tab.check = Check(win.left)
            tab.check:SetPoint("RIGHT", tab, "LEFT", -3, 0)
            win.tabs[i] = tab
        end
        tab.key, tab.check.key = s.key, s.key
        tab.label:SetText(ns.SpecName(s))
        tab:SetOn(s.key == pick)
        if s.key ~= pick and not byKey[s.key] then tab.label:SetTextColor(unpack(C.muted)) end
        tab.check:SetChecked(ns.IsTicked(s.key))
        tab:Show()
        tab.check:Show()
    end
    for i = #specs + 1, #win.tabs do win.tabs[i]:Hide(); win.tabs[i].check:Hide() end
    for _, b in ipairs(win.fights) do b:SetChecked(ns.IsTicked(b.key)) end
    current = byKey[pick]

    local notes, waiting = {}, ns.IsPending()
    if waiting then
        notes[#notes + 1] = ns.HasApp() and L["Wird simuliert. Danach einmal neu laden."] or L["Wird simuliert, wenn Simline.exe läuft. Wenn es fertig piept, neu laden."]
    elseif ns.IsStale() then
        notes[#notes + 1] = L["Deine Ausrüstung hat sich seit der Sim geändert."]
    end
    if not ns.Char().bank then notes[#notes + 1] = L["Bank noch nicht erfasst: einmal öffnen."] end
    if r and r.unknown and #r.unknown > 0 then
        local names = {}
        for i = 1, math.min(#r.unknown, 3) do names[i] = C_Item.GetItemInfo(r.unknown[i]) or ("#" .. r.unknown[i]) end
        notes[#notes + 1] = L["Kennt WoWSims nicht: %s"]:format(table.concat(names, ", ") .. (#r.unknown > 3 and " …" or ""))
    end
    win.note:SetText(table.concat(notes, "\n"))
    win.reload:SetShown(waiting)

    if not current then
        win.summary:SetText(L["Noch nicht simuliert"])
        win.detail:SetText(L["Links Häkchen setzen und auf „Simulieren“ klicken. Das lädt das Interface neu."])
        return
    end

    -- The first fight that was simmed is the profile itself, the others are its scenes.
    local own, scene = current.fight or "raid", SimlineDB.scene or "raid"
    local fights = { [own] = current }
    for k, d in pairs(current.scenes or {}) do fights[k] = d end
    if not fights[scene] then scene = own end
    for _, b in ipairs(win.scenes) do
        b:SetShown(fights[b.key] ~= nil and not current.est and not current.err)
        b:SetOn(b.key == scene)
    end
    local d = fights[scene]
    d.key, d.name, d.scene = current.key, current.name, scene
    current = d

    local p = current
    if p.err then
        win.summary:SetText(p.name)
        win.detail:SetText(p.err)
        return
    end
    if p.est then
        win.summary:SetText(p.name .. L["  |cfff2b84dgeschätzt, nicht simuliert|r"])
    elseif p.dps > 0 then
        win.summary:SetText(("%.0f DPS"):format(p.dps))
    else
        win.summary:SetText((L["%.0f Bedrohung/s · %.0f Schaden/s erlitten · %.0f Leben"]):format(p.threat, p.taken, p.health))
    end
    local status, want = ns.Status(p.set)
    local allWorn = true
    for _, s in pairs(status) do allWorn = allWorn and s == "worn" end
    local line = p.est and L["Nach Stat-Gewichten · "] or p.own and "" or L["Vorlage-Talente · "]
    if allWorn then
        line = line .. L["|cff5cd97aSet ist angelegt|r"]
    elseif p.worn then
        line = line .. L["Bei der Sim getragen: "] .. Signed(p.worn.score)
        if p.dps == 0 and not p.est then
            line = line .. (L[" (Bedr. %s, Schaden %s, Leben %s)"]):format(Signed(p.worn.threat, ""), Signed(p.worn.taken, ""), Signed(p.worn.health, ""))
        end
    end
    win.detail:SetText((line:gsub(" · $", "")))
    local n = 0
    local bySlot = {}
    for slot, k in pairs(want) do
        for _, i in pairs(p.set) do if ns.ItemKey(i) == k then bySlot[slot] = i end end
    end
    for _, slot in ipairs(LIST) do
        local i = bySlot[slot]
        if i then
            n = n + 1
            local row = win.rows[n]
            row.text:SetText("|cff9499aa" .. SLOTNAME[slot] .. "|r  " .. row:SetItem(i.id, i.e, i.s))
            row.right:SetText(STATUS[status[slot]])
            local near = {}
            for _, a in ipairs(p.alts or {}) do
                if a.slot == slot then near[#near + 1] = ("%s (%s)"):format(C_Item.GetItemInfo(a.item.id) or a.item.id, Signed(a.d)) end
            end
            row.note = #near > 0 and L["Fast gleich gut: "] .. table.concat(near, ", ") or nil
            row:Show()
        end
    end
    win.equip:Show()
    win.save:SetShown(allWorn)

    win.upTitle:SetText(#(p.upgrades or {}) + #(p.setups or {}) > 0 and L["Lohnt sich zu holen"] or "")
    local lists = {}
    for _, l in ipairs(p.lists or {}) do lists[#lists + 1] = ("%s %d/%d"):format(l.name, l.have, l.of) end
    win.upLists:SetText(table.concat(lists, " · "))
    -- Whole sets first, three at most
    local n = 0
    for i, s in ipairs(p.setups or {}) do
        if i > 3 then break end
        n = n + 1
        local row = win.ups[n]
        row:SetItem(s.items[1].id)
        row.set = s
        row.text:SetText("|cffffd100" .. (L["Set: %s, noch %d"]):format(ns.SetName(s), #s.items) .. "|r")
        row.right:SetText("|cff5cd97a" .. Signed(s.gain) .. "|r")
        row:Show()
    end
    for i, u in ipairs(p.upgrades or {}) do
        local row = win.ups[n + i]
        if not row then break end
        row.text:SetText(row:SetItem(u.id))
        row.right:SetText("|cff5cd97a" .. Signed(u.gain) .. "|r")
        row.note = (L["%s\n%s, aus: %s"]):format(u.src ~= "" and u.src or L["Herkunft unbekannt"], SLOTNAME[u.slot] or "", u.list)
        row:Show()
    end
end

-- The panel with the buffs lies over the results, right of the ticks for specs and fights.
local panel
local COLUMNS = { { 1, 2, 3 }, { 4, 5 }, { 6, 7, 8 }, { 9, 10 } } -- which groups of ns.BUFFS stand below each other

local function RefreshBuffs()
    local set, changed = ns.Buffs(panel.where)
    for _, b in ipairs(panel.where_) do b:SetOn(b.key == panel.where) end
    for _, c in ipairs(panel.checks) do
        if c.group then c:SetChecked(ns.HasClass(panel.where, c.group)) else c:SetChecked(set[c.key] == true) end
    end
    panel.hint:SetText((panel.where == "raid" and L["Gilt für den Raid-Boss."] or L["Gilt für Dungeon-Boss und Dungeon-Cleave."])
        .. " " .. L["* zählt nur gegen einzelne Ziele, nicht beim Cleave."] .. "\n" .. L["Danach auf „Simulieren“ klicken. Heiler und Charaktere unter 60 rechnen ohne Buffs."])
    panel.reset:SetShown(changed)
end

local function BuildBuffs()
    panel = CreateFrame("Frame", nil, win)
    panel:SetPoint("TOPLEFT", 186, -31)
    panel:SetPoint("BOTTOMRIGHT", -1, 1)
    panel:SetFrameLevel(win:GetFrameLevel() + 30)
    panel:EnableMouse(true)
    Fill(panel, C.win)
    panel.where, panel.where_, panel.checks = "group", {}, {}
    local title = Text(panel, 16)
    title:SetPoint("TOPLEFT", 16, -16)
    title:SetText(L["Welche Buffs sind dabei?"])
    for i, w in ipairs({ { "group", L["Dungeon"] }, { "raid", L["Raid"] } }) do
        local b = Button(panel, w[2], 100, 26, function() panel.where = w[1]; RefreshBuffs() end)
        b:SetPoint("TOPLEFT", 16 + (i - 1) * 106, -44)
        b.key = w[1]
        panel.where_[i] = b
    end
    local group = Button(panel, L["Aus meiner Gruppe"], 170, 26, function()
        if not ns.BuffsFromGroup(panel.where) then ns.Print(L["Du bist gerade in keiner Gruppe."]) end
        RefreshBuffs()
    end)
    group:SetPoint("TOPLEFT", 244, -44)
    panel.reset = Button(panel, L["Standard"], 100, 26, function() ns.ResetBuffs(panel.where); RefreshBuffs() end)
    panel.reset:SetPoint("LEFT", group, "RIGHT", 6, 0)
    local function Line(col, y, name, color, click)
        local c = CreateFrame("CheckButton", nil, panel, "UICheckButtonTemplate")
        c:SetSize(24, 24)
        c:SetPoint("TOPLEFT", 12 + (col - 1) * 181 + (color and 0 or 12), y)
        c:SetScript("OnClick", function(self) click(self:GetChecked() and true or false); RefreshBuffs() end)
        local label = Text(panel, color and 14 or 13, color)
        label:SetPoint("LEFT", c, "RIGHT", 3, 0)
        label:SetText(name)
        c.group, c.key = false, false
        panel.checks[#panel.checks + 1] = c
        return c
    end
    for col, groups in ipairs(COLUMNS) do
        local y = -86
        for _, i in ipairs(groups) do
            local g = ns.BUFFS[i]
            local color = RAID_CLASS_COLORS and RAID_CLASS_COLORS[g.class]
            local name = g.class == "SELF" and L["Verbrauch"] or LOCALIZED_CLASS_NAMES_MALE and LOCALIZED_CLASS_NAMES_MALE[g.class] or g.class
            Line(col, y, name, color and { color.r, color.g, color.b } or C.accent, function(on) ns.SetClass(panel.where, g, on) end).group = g
            for _, b in ipairs(g) do
                y = y - 23
                Line(col, y, L[b.name], nil, function(on) ns.SetBuff(panel.where, b.key, on) end).key = b.key
            end
            y = y - 34
        end
    end
    panel.hint = Text(panel, 12, C.muted)
    panel.hint:SetPoint("BOTTOMLEFT", 16, 16)
    panel.hint:SetWidth(560)
    panel.hint:SetWordWrap(true)
    local done = Button(panel, L["Fertig"], 110, 28, function() ns.ToggleBuffs() end)
    done:SetPoint("BOTTOMRIGHT", -14, 14)
    done:SetOn(true)
    panel:Hide()
end

function ns.ToggleBuffs()
    if not win then Build() end
    if not panel then BuildBuffs() end
    panel:SetShown(not panel:IsShown())
    win.buffs:SetOn(panel:IsShown())
    if panel:IsShown() then RefreshBuffs() end
end

-- "Really?" over the window, before the interface is reloaded
local ask
function ns.Confirm(text, yes)
    if not win then Build() end
    if not ask then
        ask = CreateFrame("Frame", nil, win)
        ask:SetAllPoints()
        ask:SetFrameLevel(win:GetFrameLevel() + 50)
        ask:EnableMouse(true) -- nothing behind it can be clicked meanwhile
        Fill(ask, { 0, 0, 0, 0.6 })
        local edge = CreateFrame("Frame", nil, ask)
        edge:SetSize(422, 152)
        edge:SetPoint("CENTER")
        Fill(edge, C.accent)
        local box = CreateFrame("Frame", nil, edge)
        box:SetPoint("TOPLEFT", 1, -1)
        box:SetPoint("BOTTOMRIGHT", -1, 1)
        Fill(box, C.card)
        ask.text = Text(box, 16)
        ask.text:SetPoint("TOP", 0, -20)
        local hint = Text(box, 13, C.muted)
        hint:SetPoint("TOP", ask.text, "BOTTOM", 0, -10)
        hint:SetWidth(390)
        hint:SetWordWrap(true)
        hint:SetJustifyH("CENTER")
        hint:SetText(L["Dafür wird das Interface jetzt neu geladen (/reload)."])
        ask.yes = ReloadButton(box, L["Neu laden & simulieren"], 190, 30, function() ask.go() end)
        ask.yes:SetPoint("BOTTOMRIGHT", box, "BOTTOM", 35, 16)
        ask.yes:SetOn(true)
        ask.no = Button(box, L["Abbrechen"], 110, 30, function() ask:Hide() end)
        ask.no:SetPoint("LEFT", ask.yes, "RIGHT", 10, 0)
        win:HookScript("OnHide", function() ask:Hide() end)
    end
    ask.text:SetText(text)
    ask.go = yes
    ask:Show()
end

-- A small bar at the top of the screen with a button to reload: only a click may do that.
local offer
function ns.Offer(text)
    if InCombatLockdown() then
        C_Timer.After(15, function() ns.Offer(text) end)
        return
    end
    if not offer then
        offer = CreateFrame("Frame", "SimlineOffer", UIParent)
        offer:SetSize(470, 40)
        offer:SetPoint("TOP", 0, -90)
        offer:SetFrameStrata("HIGH")
        Fill(offer, C.head)
        offer.text = Text(offer, 14)
        offer.text:SetPoint("LEFT", 12, 0)
        local close = Button(offer, "×", 26, 26, function() offer:Hide() end)
        close:SetPoint("RIGHT", -7, 0)
        local go = ReloadButton(offer, L["Neu laden"], 100, 26)
        go:SetPoint("RIGHT", close, "LEFT", -6, 0)
        go:SetOn(true)
    end
    offer.text:SetText("|cff4fc3f7Simline|r  " .. text)
    offer:Show()
end

function ns.Toggle()
    if not win then Build() end
    win:SetShown(not win:IsShown())
    if win:IsShown() then ns.Snapshot(); ns.Refresh() end
end

-- Item tooltips say which of the best sets an item belongs to.
if TooltipDataProcessor and Enum.TooltipDataType then
    TooltipDataProcessor.AddTooltipPostCall(Enum.TooltipDataType.Item, function(tip, data)
        if tip ~= GameTooltip or not data or not data.id or not SimlineDB then return end
        local r = ns.Results()
        if not r then return end
        local names, gain = {}, nil
        for _, p in ipairs(r.profiles) do
            local function In(set)
                for _, i in pairs(set or {}) do if i.id == data.id then return true end end
            end
            local hit = In(p.set)
            for _, d in pairs(p.scenes or {}) do hit = hit or In(d.set) end
            if hit then names[#names + 1] = p.name end
            for _, u in ipairs(p.upgrades or {}) do
                if u.id == data.id then gain = (gain and gain .. ", " or "") .. p.name .. " " .. Signed(u.gain) end
            end
        end
        if #names > 0 then tip:AddLine(L["Simline: im besten Set für "] .. table.concat(names, ", "), 0.31, 0.765, 0.969, true) end
        if gain then tip:AddLine(L["Simline: Upgrade für "] .. gain, 0.36, 0.85, 0.48, true) end
    end)
end
