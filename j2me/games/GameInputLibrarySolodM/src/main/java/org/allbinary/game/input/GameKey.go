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
// jpackage org.allbinary.game.input

// jclass GameKey extends Input
var GameKey__sinit int64 = 0
var GameKey__sv_NULL_GAME_KEY int64 = 0
func GameKey__sget_NULL_GAME_KEY() int64 {
    GameKey__clinit()
    return GameKey__sv_NULL_GAME_KEY
    return 0
}
func GameKey__sset_NULL_GAME_KEY(v int64) int64 {
    GameKey__clinit()
    GameKey__sv_NULL_GAME_KEY = v
    return v
    return 0
}
func GameKey__clinit() int64 {
    if (GameKey__sinit != 0) {
        return 0
    }
    GameKey__sinit = 1
    Input__clinit()
    GameKey__sv_NULL_GAME_KEY = GameKey__new_2((-1), jgetf_NULL_STRING(StringUtil__s_getInstance_0()))
    return 0
    return 0
}
func GameKey__initFields(this int64) int64 {
    return 0
    return 0
}
func GameKey__init_2(this int64, p_key int64, p_name int64) int64 {
    var l_key int64 = p_key
    _ = l_key
    var l_name int64 = p_name
    _ = l_name
        Input__init_2(this, l_key, l_name)
        if (jexc != 0) {
    return 0
    }
        GameKey__initFields(this)
    return 0
    return 0
}
func GameKey__new_2(p_key int64, p_name int64) int64 {
    GameKey__clinit()
    var this int64 = jnew(jcid_GameKey, jsize_GameKey)
    _ = this
    GameKey__init_2(this, p_key, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKey__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_5499f030a977, "GameKey ")), Input__m_toString_0(this)))
    return 0
    return 0
}
var jls_5499f030a977 int64 = 0

