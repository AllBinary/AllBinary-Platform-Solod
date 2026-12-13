//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.score

// jclass HighScoreCommands extends Object
// jfield HighScoreCommands DISPLAY PERSONAL WORLD
var HighScoreCommands__sinit int64 = 0
var HighScoreCommands__sv_instance int64 = 0
func HighScoreCommands__sget_instance() int64 {
    HighScoreCommands__clinit()
    return HighScoreCommands__sv_instance
    return 0
}
func HighScoreCommands__sset_instance(v int64) int64 {
    HighScoreCommands__clinit()
    HighScoreCommands__sv_instance = v
    return v
    return 0
}
func HighScoreCommands__clinit() int64 {
    if (HighScoreCommands__sinit != 0) {
        return 0
    }
    HighScoreCommands__sinit = 1
    Object__clinit()
    HighScoreCommands__sv_instance = HighScoreCommands__new_0()
    return 0
    return 0
}
func HighScoreCommands__initFields(this int64) int64 {
    HighScoreCommands__uset_DISPLAY(this, Command__new_4(jr_literal(&jls_8235a7e8b049, "Scores"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    HighScoreCommands__uset_PERSONAL(this, Command__new_4(jr_literal(&jls_0501e3e5da02, "Personal"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    HighScoreCommands__uset_WORLD(this, Command__new_4(jr_literal(&jls_362dc0726aa6, "World"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HighScoreCommands__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return HighScoreCommands__initFields(this)
    return 0
}
func HighScoreCommands__new_0() int64 {
    HighScoreCommands__clinit()
    var this int64 = jnew(jcid_HighScoreCommands, jsize_HighScoreCommands)
    _ = this
    HighScoreCommands__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoreCommands__s_getInstance_0() int64 {
    HighScoreCommands__clinit()
        return HighScoreCommands__sget_instance()
    return 0
    return 0
}
var jls_8235a7e8b049 int64 = 0
var jls_0501e3e5da02 int64 = 0
var jls_362dc0726aa6 int64 = 0

