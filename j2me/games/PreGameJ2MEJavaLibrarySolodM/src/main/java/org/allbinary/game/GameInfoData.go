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
// jpackage org.allbinary.game

// jclass GameInfoData extends Object
// jfield GameInfoData GAME_TYPE GAME_MODE PLAYER_TYPE HIGHEST_LEVEL CURRENT_LEVEL SOFTWARE_INFORMATION
var GameInfoData__sinit int64 = 0
var GameInfoData__sv_instance int64 = 0
func GameInfoData__sget_instance() int64 {
    GameInfoData__clinit()
    return GameInfoData__sv_instance
    return 0
}
func GameInfoData__sset_instance(v int64) int64 {
    GameInfoData__clinit()
    GameInfoData__sv_instance = v
    return v
    return 0
}
func GameInfoData__clinit() int64 {
    if (GameInfoData__sinit != 0) {
        return 0
    }
    GameInfoData__sinit = 1
    Object__clinit()
    GameInfoData__sv_instance = GameInfoData__new_0()
    return 0
    return 0
}
func GameInfoData__initFields(this int64) int64 {
    GameInfoData__uset_GAME_TYPE(this, jr_literal(&jls_b080302e05b5, "GAME_TYPE"))
    if (jexc != 0) {
        return 0
    }
    GameInfoData__uset_GAME_MODE(this, jr_literal(&jls_9b43301ae521, "GAME_MODE"))
    if (jexc != 0) {
        return 0
    }
    GameInfoData__uset_PLAYER_TYPE(this, jr_literal(&jls_347740abf01a, "PLAYER_TYPE"))
    if (jexc != 0) {
        return 0
    }
    GameInfoData__uset_HIGHEST_LEVEL(this, jr_literal(&jls_643b5a983755, "HIGHEST_LEVEL"))
    if (jexc != 0) {
        return 0
    }
    GameInfoData__uset_CURRENT_LEVEL(this, jr_literal(&jls_5811bc196049, "CURRENT_LEVEL"))
    if (jexc != 0) {
        return 0
    }
    GameInfoData__uset_SOFTWARE_INFORMATION(this, jr_literal(&jls_8aa4fa60c05e, "SOFTWARE_INFORMATION"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInfoData__s_getInstance_0() int64 {
    GameInfoData__clinit()
        return GameInfoData__sget_instance()
    return 0
    return 0
}
func GameInfoData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameInfoData__initFields(this)
    return 0
    return 0
}
func GameInfoData__new_0() int64 {
    GameInfoData__clinit()
    var this int64 = jnew(jcid_GameInfoData, jsize_GameInfoData)
    _ = this
    GameInfoData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_b080302e05b5 int64 = 0
var jls_9b43301ae521 int64 = 0
var jls_347740abf01a int64 = 0
var jls_643b5a983755 int64 = 0
var jls_5811bc196049 int64 = 0
var jls_8aa4fa60c05e int64 = 0

