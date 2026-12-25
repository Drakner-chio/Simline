-- Simline: the button at the minimap and the entry in the minimap's addon menu. Both open the window.

local _, ns = ...
local L = ns.L

local button

local function Tip(owner)
    GameTooltip:SetOwner(owner, "ANCHOR_LEFT")
    GameTooltip:AddLine("Simline", 0.31, 0.765, 0.969)
    if ns.IsPending() then
        GameTooltip:AddLine(L["Wird simuliert. Danach einmal neu laden."], 0.95, 0.72, 0.3)
    elseif ns.IsStale() then
        GameTooltip:AddLine(L["Deine Ausrüstung hat sich seit der Sim geändert."], 0.95, 0.72, 0.3)
    end
    GameTooltip:AddLine(L["Klick: Fenster öffnen oder schließen"], 0.93, 0.94, 0.96)
    GameTooltip:AddLine(L["Ziehen: Knopf verschieben. /simline minimap blendet ihn aus."], 0.58, 0.61, 0.67)
    GameTooltip:Show()
end

local function Place()
    local angle, radius = math.rad(SimlineDB.minimapAngle or 195), Minimap:GetWidth() / 2 + 10
    button:ClearAllPoints()
    button:SetPoint("CENTER", Minimap, "CENTER", math.cos(angle) * radius, math.sin(angle) * radius)
end

local function Build()
    -- The global name lets addons that gather minimap buttons find it.
    button = CreateFrame("Button", "SimlineMinimapButton", Minimap)
    button:SetSize(31, 31)
    button:SetFrameStrata("MEDIUM")
    button:SetFrameLevel(8)
    button:RegisterForClicks("LeftButtonUp", "RightButtonUp")
    button:RegisterForDrag("LeftButton")
    button:SetHighlightTexture("Interface\\Minimap\\UI-Minimap-ZoomButton-Highlight")
    local icon = button:CreateTexture(nil, "BACKGROUND")
    icon:SetSize(20, 20)
    icon:SetTexture("Interface\\AddOns\\Simline\\media\\Logo")
    icon:SetPoint("TOPLEFT", 6, -5)
    local border = button:CreateTexture(nil, "OVERLAY")
    border:SetSize(53, 53)
    border:SetTexture("Interface\\Minimap\\MiniMap-TrackingBorder")
    border:SetPoint("TOPLEFT")
    button:SetScript("OnClick", function() ns.Toggle() end)
    button:SetScript("OnEnter", Tip)
    button:SetScript("OnLeave", function() GameTooltip:Hide() end)
    button:SetScript("OnDragStart", function(self)
        self:SetScript("OnUpdate", function()
            local mx, my = Minimap:GetCenter()
            local px, py = GetCursorPosition()
            local scale = Minimap:GetEffectiveScale()
            SimlineDB.minimapAngle = math.deg(math.atan2(py / scale - my, px / scale - mx))
            Place()
        end)
    end)
    button:SetScript("OnDragStop", function(self) self:SetScript("OnUpdate", nil) end)
    Place()
end

function ns.UpdateMinimap()
    local show = not SimlineDB.noMinimap
    if show and not button and Minimap then Build() end
    if button then button:SetShown(show) end
end

-- The names are in the TOC.
function Simline_OnCompartmentClick() ns.Toggle() end
function Simline_OnCompartmentEnter(_, owner) Tip(owner) end
function Simline_OnCompartmentLeave() GameTooltip:Hide() end
