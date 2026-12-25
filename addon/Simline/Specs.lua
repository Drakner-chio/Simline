-- The specs the sim knows, by class. A test of the program compares this list with its own.

local _, ns = ...

ns.SPECS = {
    WARRIOR = {
        { key = "prot_balanced", name = "Prot Ausgewogen" },
        { key = "prot_survival", name = "Prot Überleben", goal = true },
        { key = "prot_threat", name = "Prot Bedrohung", goal = true },
        { key = "fury", name = "Fury" },
        { key = "fury2h", name = "Fury Zweihand" },
        { key = "arms", name = "Arms" },
    },
    PALADIN = {
        { key = "pprot_balanced", name = "Schutz Ausgewogen" },
        { key = "pprot_survival", name = "Schutz Überleben", goal = true },
        { key = "pprot_threat", name = "Schutz Bedrohung", goal = true },
        { key = "ret", name = "Vergeltung" },
        { key = "ret_shock", name = "Heiliger Schock" },
        { key = "holy_pal", name = "Heilig" },
    },
    HUNTER = {
        { key = "bm", name = "Tierherrschaft" },
        { key = "mm", name = "Treffsicherheit" },
        { key = "sv", name = "Überleben" },
        { key = "sv_weave", name = "Überleben Weaving" },
        { key = "sv_melee", name = "Überleben Nahkampf" },
    },
    ROGUE = {
        { key = "mutilate", name = "Verstümmeln" },
        { key = "combat_sinister_strike", name = "Kampf Finsterer Stoß" },
        { key = "combat_venom", name = "Kampf Gift" },
        { key = "combat_backstab", name = "Kampf Meucheln" },
        { key = "subtlety_death_mark", name = "Täuschung" },
        { key = "hemo_seal_fate", name = "Blutsturz" },
    },
    PRIEST = {
        { key = "shadow", name = "Schatten" },
        { key = "disc", name = "Disziplin" },
        { key = "holy_priest", name = "Heilig" },
    },
    SHAMAN = {
        { key = "elemental", name = "Elementar" },
        { key = "enhancement", name = "Verstärkung" },
        { key = "resto_sham", name = "Wiederherstellung" },
    },
    MAGE = {
        { key = "arcane", name = "Arkan" },
        { key = "arcane_fire", name = "Arkan Feuer" },
        { key = "fire", name = "Feuer" },
        { key = "ffb", name = "Frostfeuer" },
        { key = "frost_incin", name = "Frost Einäschern" },
        { key = "frost_med", name = "Frost Meditation" },
    },
    WARLOCK = {
        { key = "aff_wrack", name = "Gebrechen" },
        { key = "demo_shadow_brand", name = "Dämonologie Schatten" },
        { key = "demo_fire_brand", name = "Dämonologie Feuer" },
        { key = "destro", name = "Zerstörung" },
    },
    DRUID = {
        { key = "balance", name = "Gleichgewicht" },
        { key = "cat", name = "Katze" },
        { key = "bear_balanced", name = "Bär Ausgewogen" },
        { key = "bear_survival", name = "Bär Überleben", goal = true },
        { key = "bear_threat", name = "Bär Bedrohung", goal = true },
        { key = "resto_druid", name = "Wiederherstellung" },
    },
}
