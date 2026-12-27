# Runs the addon against a small stand-in for the game: export, results, window, equipping.
import sys, re
from lupa.lua51 import LuaRuntime
root = sys.argv[1]; results = sys.argv[2] + '/Interface/AddOns/Simline/Results.lua'
lua = LuaRuntime(unpack_returned_tuples=True)
lua.execute(r'''
unpack = unpack
local mt = {}
local function widget()
  local w = { scripts = {}, shown = true, text = "" }
  return setmetatable(w, mt)
end
texts = {}
local impl = {
  SetScript = function(s, k, f) s.scripts[k] = f end, Show = function(s) s.shown = true end, Hide = function(s) s.shown = false end,
  SetShown = function(s, v) s.shown = v and true or false end, IsShown = function(s) return s.shown end,
  SetChecked = function(s, v) s.checked = v end, GetChecked = function(s) return s.checked end,
  SetText = function(s, t) assert(type(t) == "string" or type(t) == "number", "SetText " .. type(t)); s.text = t end,
  CreateTexture = widget, CreateFontString = function() local w = widget(); texts[#texts+1] = w; return w end,
}
mt.__index = function(_, k) return impl[k] or function() end end
frames = {}
named = {}
function CreateFrame(_, name) local w = widget(); frames[#frames+1] = w; if name then named[name] = w end; return w end
Minimap = widget(); impl.GetFrameLevel = function() return 1 end
function impl.SetAttribute(s, k, v) s.attr = rawget(s, "attr") or {}; s.attr[k] = v end
function impl.HookScript(s, k, f) local old = s.scripts[k]; s.scripts[k] = function(...) if old then old(...) end f(...) end end
for _, k in ipairs({ "GetLeft", "GetBottom", "GetEffectiveScale", "GetWidth", "GetHeight" }) do impl[k] = function() return 10 end end
 Minimap.GetWidth = function() return 140 end
UIParent = widget(); GameTooltip = widget(); UISpecialFrames = {}; SlashCmdList = {}
tinsert = table.insert; date = os.date; time = os.time
function strsplit(sep, s) local o = {}; for p in (s .. sep):gmatch("(.-)" .. sep) do o[#o+1] = p end; return unpack(o) end
said = {}; function print(t) said[#said+1] = t end
timers = {}
C_Timer = { After = function(_, f) timers[#timers+1] = f end, NewTicker = function(_, f) local t = {}; ticker = f; function t:Cancel() ticker = nil end; return t end }
Enum = { BagIndex = { Backpack = 0, Bank = -1, CharacterBankTab_1 = 6 } }
NUM_BAG_SLOTS = 4
combat = false; function InCombatLockdown() return combat end
function UnitClass() return "Krieger", "WARRIOR" end
function UnitFullName() return "Testo", "Sterone" end
function GetNormalizedRealmName() return "Forever" end
function UnitRace() return "Orc", "Orc" end
function UnitLevel() return 60 end
function GetProfessions() return 1, 2, nil, 4 end
function GetProfessionInfo(i) return "x", 1, 300, 300, 1, 1, ({164, 186, 0, 356})[i] end
reloads = 0; function ReloadUI() error('the game blocks this') end
locale = "deDE"; function GetLocale() return locale end
worn, bags, bankbag, cursor = {}, {}, {}, nil
local function lk(k) if not k then return end local i, e, s = k:match("(%d+):(%d+):(%d+)"); return ("|cnIQ4:|Hitem:%s:%s:::::%s:60|h[Item]|h|r"):format(i, e == "0" and "" or e, s == "0" and "" or s) end
function GetInventoryItemLink(_, s) return lk(worn[s]) end
C_Item = { GetItemInfo = function(l) return "Item " .. tostring(l), "link", 4 end, GetItemInfoInstant = function() return 1, "", "", "INVTYPE_HEAD" end,
  GetItemIconByID = function() return 1 end, GetItemQualityByID = function() return 4 end, RequestLoadItemDataByID = function() end }
local function cont(b) return b == 0 and bags or b == 6 and bankbag or {} end
C_Container = { GetContainerNumSlots = function(b) return (b == 0 or b == 6) and 80 or 0 end, GetContainerItemLink = function(b, s) return lk(cont(b)[s]) end,
  GetContainerItemInfo = function() return { isLocked = false } end,
  PickupContainerItem = function(b, s) cursor = { t = cont(b), s = s } end }
function PickupInventoryItem(s) if cursor then cursor.t[cursor.s], worn[s] = worn[s], cursor.t[cursor.s]; cursor = nil else cursor = { t = worn, s = s } end end
function CursorHasItem() return cursor ~= nil end function ClearCursor() cursor = nil end
function IsInventoryItemLocked() return false end
C_Traits = { GetConfigInfo = function() return { treeIDs = { 1 } } end, GetTreeNodes = function() return { 1, 2 } end,
  GetNodeInfo = function(_, n) return { currentRank = n == 1 and 5 or 3, activeEntry = { entryID = n } } end,
  GetEntryInfo = function(_, e) return { definitionID = e == 1 and 135507 or 135488 } end }
C_ClassTalents = { GetActiveConfigID = function() return 1 end }
''')
ns = lua.table()
load = lua.eval('function(src, name, ns) local f, e = loadstring(src, name); if not f then error(e) end; f("Simline", ns) end')
sv = open(results.replace('Interface/AddOns/Simline/Results.lua', 'WTF/Account/TEST/SavedVariables/Simline.lua')).read()
exp = re.search(r'items=([^"]*)', sv).group(1).split(',')
g = lua.globals(); n = m = 0
for i in exp:
    key, where = i.rsplit(':', 1)
    if where[0] == 'e': g.worn[int(where[1:])] = key
    elif where == 'b': n += 1; g.bags[n] = key
    else: m += 1; g.bankbag[m] = key
lua.execute(open(results).read())
for f in ('Locale', 'Specs', 'Buffs', 'Talents', 'Core', 'Equip', 'Window', 'Minimap'): load(open(f'{root}/Simline/{f}.lua').read(), f, ns)
ev = next(f for f in g.frames.values() if f.scripts['OnEvent'])
fire = ev.scripts['OnEvent']
def flush():
    t = list(g.timers.values()); g.timers = lua.table()
    for x in t: x()
stale = lua.eval('SimlineResults')
lua.execute('SimlineResults = { format = 1, chars = {} }')   # what a leftover SimlineData folder does
fire(ev, 'ADDON_LOADED', 'Simline'); fire(ev, 'PLAYER_ENTERING_WORLD'); flush()
fire(ev, 'BANKFRAME_OPENED'); flush(); fire(ev, 'BANKFRAME_CLOSED')
assert g.SimlineDB.export['Testo Sterone-Forever'] is None, 'nothing is handed on without a click'
ns.Request(); assert g.reloads == 0, 'asks first'
assert any('Skillungen: 6, Kämpfe: 3' in str(f.text) for f in g.texts.values())
ns.Request(True)
out = g.SimlineDB.export['Testo Sterone-Forever']
assert ';v=2;want=prot_balanced,prot_survival,prot_threat,fury,fury2h,arms;fights=raid,boss,pack;rb=;db=fort,food,oil;ic=' in out, out[:300]
icons = re.search(r';ic=([^;]*);items=', out).group(1).split(',')
assert {i.split(':')[0] for i in exp} <= {i.split(':')[0] for i in icons}, 'an owned item without icon'
assert all(re.fullmatch(r'\d+:1:4', i) for i in icons) and len(icons) == len({i for i in icons})
assert ns.IsPending()
print(out[:260])
assert 'tal.3=03--05' in out, out
assert sorted(out.split('items=')[1].split(',')) == sorted(exp), 'export differs from the bags'
assert not ns.IsStale(), 'fresh results count as stale'
g.SlashCmdList.SIMLINE(''); 
r = ns.Results(); r = r[0] if isinstance(r, tuple) else r
for p in r.profiles.values():
    g.SimlineDB.pick = p.key; ns.Refresh()
    st = ns.Status(p.set); st = st[0] if isinstance(st, tuple) else st
    c = {}
    for v in st.values(): c[v] = c.get(v, 0) + 1
    assert 'gone' not in c, (p.key, dict(st.items()))
    # out of the bank first, as the player does
    for s, v in list(g.bankbag.items()): n += 1; g.bags[n] = v; g.bankbag[s] = None
    ns.Equip(p.set, None); k = 0
    while g.ticker and k < 200: g.ticker(); k += 1
    st = ns.Status(p.set); st = st[0] if isinstance(st, tuple) else st
    assert all(v == 'worn' for v in st.values()), (p.key, dict(st.items()))
    print(p.key, c, 'angelegt nach', k, 'Schritten')
fire(ev, 'BAG_UPDATE_DELAYED'); flush()
g.combat = True; ns.Equip(p.set, None); g.combat = False
g.SlashCmdList.SIMLINE('ignore |Hitem:280904::|h'); print('\n'.join(g.said.values()))
assert ns.IsStale(), 'ignored item should ask for a new sim'
assert '280904:' in g.SimlineDB.export['Testo Sterone-Forever'], 'waits for the click'
ns.Request(True)
assert '280904:' not in g.SimlineDB.export['Testo Sterone-Forever']

# The companion app: sets as lists, a hint when results should be there, and English texts
def fresh(locale, res):
    n = lua.table()
    g.locale, g.said, g.timers, g.frames = locale, lua.table(), lua.table(), lua.table()
    lua.execute(res)
    for f in ('Locale', 'Specs', 'Buffs', 'Talents', 'Core', 'Equip', 'Window', 'Minimap'): load(open(f'{root}/Simline/{f}.lua').read(), f, n)
    e = next(f for f in g.frames.values() if f.scripts['OnEvent'])
    e.scripts['OnEvent'](e, 'ADDON_LOADED', 'Simline')
    return n, lambda *a: e.scripts['OnEvent'](e, *a)
def shown(): return ' '.join(str(f.text) for f in g.frames.values())
def n_texts(): return list(g.texts.values())
offers = lua.table()
n, ev2 = fresh('enUS', '''SimlineResults = { format = 1, app = true, chars = {} }''')
n.Offer = lambda t: lua.eval('function(o, t) o[#o+1] = t end')(offers, t)
for k in ('prot_survival', 'prot_threat', 'fury', 'fury2h', 'arms', 'raid', 'boss', 'pack'): n.Tick(k, False)
rel = g.reloads; n.Request(); assert g.reloads == rel, 'no fight ticked'
n.Tick('pack', True); n.Request(); assert g.reloads == rel, 'asks first'
assert any(f.text == 'Reload and sim' for f in n_texts())

yes = next(f for f in n_texts() if f.text == 'Reload and sim')
btn = lua.eval('function() for _, f in ipairs(frames) do if type(rawget(f, "label")) == "table" and rawget(f, "label").text == "Reload and sim" then return f end end end')()
assert btn is not None
g.combat = True; btn.scripts['OnEnter'](btn); assert g.named['SimlineReloadButton'] is None, 'no secure button in combat'
g.combat = False; btn.scripts['OnEnter'](btn); cover = g.named['SimlineReloadButton']
assert cover.shown and cover.attr['macrotext'] == '/reload' and cover.attr['type'] == 'macro' and cover.attr['useOnKeyDown'] is False
g.SimlineDB.export['Testo Sterone-Forever'] = None
cover.scripts['PreClick'](cover)          # the job is written down before the game reloads
cover.scripts['OnLeave'](cover); assert not cover.shown
btn.scripts['OnEnter'](btn); assert cover.shown; btn.scripts['OnHide'](btn); assert not cover.shown, 'goes with the button below'
btn.scripts['OnEnter'](btn); cover.scripts['OnEvent'](cover); assert not cover.shown, 'gone before combat'
btn.scripts['OnClick'](btn); assert 'type /reload' in str(list(g.said.values()))
assert ';want=prot_balanced;fights=pack;rb=;db=fort,food,oil;ic=' in g.SimlineDB.export['Testo Sterone-Forever']
ev2('PLAYER_ENTERING_WORLD'); flush()
assert list(offers.values()) == ['Your sim should be done.'], list(offers.values())
assert g.SimlineDB.chars['Testo Sterone-Forever'].asked.at and 'done at about' in n.WaitText()
ev2('PLAYER_ENTERING_WORLD'); flush()
n, ev2 = fresh('enUS', '''SimlineResults = { format = 1, app = true, chars = {} }''')
n.Offer = lambda t: lua.eval('function(o, t) o[#o+1] = t end')(offers, t)
ev2('PLAYER_ENTERING_WORLD'); flush()
n, ev2 = fresh('enUS', '''SimlineResults = { format = 1, app = true, chars = {} }''')
n.Offer = lambda t: lua.eval('function(o, t) o[#o+1] = t end')(offers, t)
ev2('PLAYER_ENTERING_WORLD'); flush()
assert len(offers) == 1, 'one hint per click'
assert 'Being simmed' in str(list(g.said.values())), 'later in the chat'
owned = n.OwnedKey(g.SimlineDB.export['Testo Sterone-Forever'])
wid, went, wsuf = g.worn[1].split(':')
n, ev2 = fresh('enUS', 'SimlineResults = { format = 1, app = true, chars = { ["Testo Sterone-Forever"] = { t = 5, total = 1, bank = true, sim = "v1", took = 600, want = "prot_balanced|pack||fort,food,oil", owned = "%s", unknown = { 7, 8 }, profiles = {'
  '{ key = "prot_balanced", name = "Schutz", fight = "boss", own = true, est = false, dps = 0, threat = 900, taken = 100, health = 8000, set = { { slot = 1, id = %s, e = %s, s = %s } }, alts = {}, '
  'upgrades = { { id = 5, slot = 1, gain = 2.5, src = "Händler: Bob", list = "BiS" } }, setups = { { id = 189, name = "Battlegear of Valor", n = 4, gain = 3.1, items = { { id = 7, slot = 1, src = "Händler: Bob" }, { id = 8, slot = 3, src = "" } } } }, lists = { { name = "BiS Ausgewogen", have = 1, of = 2 } }, '
  'scenes = { pack = { own = true, est = false, dps = 0, threat = 1234, taken = 50, health = 8000, set = { { slot = 1, id = 77, e = 0, s = 0 } }, alts = {}, upgrades = {}, lists = {} } } } } } } }' % (owned, wid, went, wsuf))
ev2('PLAYER_ENTERING_WORLD')
assert not n.IsStale() and not n.IsPending()
w = g.SimlineDB.chars['Testo Sterone-Forever'].asked
assert abs(g.SimlineDB.pace - min(2, 600 / ((owned.count(',') + 40) * w.count))) < 1e-6, g.SimlineDB.pace
g.SimlineDB.pick = None; g.SlashCmdList.SIMLINE('')
r = n.Results(); r = r[0] if isinstance(r, tuple) else r
p = r.profiles[1]
assert p.set[1].id == int(wid) and p.upgrades[1].src == 'Vendor: Bob' and p.lists[1].name == 'BiS balanced' and p.name != 'Schutz', p.name
st = n.Status(p.set); st = st[0] if isinstance(st, tuple) else st
assert st[1] == 'worn'
assert any('Not known to WoWSims: Item 7, Item 8' in str(f.text) for f in n_texts()), 'unknown items'
row = next(f for f in g.frames.values() if type(f.set).__name__ == '_LuaTable' and f.set.id == 189)
assert 'Set: Battlegear of Valor, 2 to go' in str(row.text.text), row.text.text
row.scripts['OnEnter'](row)
text = str(list(g.said.values()))
assert 'New results: 1 of 1' in text, text
g.SimlineDB.scene = 'pack'; n.Refresh()
assert any('1234 threat/s' in str(f.text) for f in n_texts()), 'dungeon cleave'
g.SimlineDB.scene = 'raid'; n.Refresh()
assert any('900 threat/s' in str(f.text) for f in n_texts())
g.SimlineDB.scene = None
g.SimlineDB.pick = 'arms'; n.Refresh()
assert any('Not simmed yet' in str(f.text) for f in n_texts())
n.Tick('arms', True); assert n.IsTicked('arms') and not n.IsTicked('fury')
lua.execute('''grouped = false; party = { party1 = "SHAMAN", party2 = "PRIEST", party3 = "PALADIN", party4 = "WARRIOR" }
function IsInGroup() return grouped end function IsInRaid() return false end function UnitIsUnit() return false end
function UnitExists(u) return party[u] ~= nil end
local old = UnitClass; function UnitClass(u) if party[u] then return party[u], party[u] end return old(u) end''')
n.ToggleBuffs(); assert any('Which buffs' in str(f.text) for f in n_texts())
assert n.BuffsFromGroup('group') is False
g.grouped = True; assert n.BuffsFromGroup('group') is True
assert n.BuffList('group') == 'fort,kings,soe,wf,shout,sunder,food,oil', n.BuffList('group')
assert n.BuffList('raid') == ''
n.SetBuff('raid', 'wf', False); assert ',wf,' not in n.BuffList('raid') and 'flask' in n.BuffList('raid')
n.ResetBuffs('raid'); assert n.BuffList('raid') == ''
for grp in n.BUFFS.values(): n.SetClass('group', grp, False)
assert n.BuffList('group') == 'none'
n.SetClass('group', n.BUFFS[8], True); assert n.BuffList('group') == 'trueshot,mark'
n.ToggleBuffs()
n.Offer('x')
b = g.named['SimlineMinimapButton']; win = g.named['SimlineWindow']
was = win.shown; b.scripts['OnClick'](b); assert win.shown != was; b.scripts['OnClick'](b); assert win.shown == was
b.scripts['OnEnter'](b); g.Simline_OnCompartmentEnter(None, b)
g.SlashCmdList.SIMLINE('minimap'); assert not b.shown; g.SlashCmdList.SIMLINE('minimap'); assert b.shown
g.SlashCmdList.SIMLINE('share off'); assert g.SimlineDB.chars['Testo Sterone-Forever'].share is False
g.SlashCmdList.SIMLINE('share on'); assert g.SimlineDB.chars['Testo Sterone-Forever'].share is True
print('OK')
