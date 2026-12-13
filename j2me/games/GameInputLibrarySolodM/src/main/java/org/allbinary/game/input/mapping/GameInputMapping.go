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
// jpackage org.allbinary.game.input.mapping

// jclass GameInputMapping extends Object
// jfield GameInputMapping name gameKey
var GameInputMapping__sinit int64 = 0
func GameInputMapping__clinit() int64 {
    if (GameInputMapping__sinit != 0) {
        return 0
    }
    GameInputMapping__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameInputMapping__initFields(this int64) int64 {
    GameInputMapping__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GameInputMapping__uset_gameKey(this, GameKey__sget_NULL_GAME_KEY())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInputMapping__init_2(this int64, p_name int64, p_gameKey int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameInputMapping__initFields(this)
        jm_setName_1__hS(this, l_name)
        if (jexc != 0) {
    return 0
    }
        jm_setGameKey_1__hO__xGameKey(this, l_gameKey)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInputMapping__new_2(p_name int64, p_gameKey int64) int64 {
    GameInputMapping__clinit()
    var this int64 = jnew(jcid_GameInputMapping, jsize_GameInputMapping)
    _ = this
    GameInputMapping__init_2(this, p_name, p_gameKey)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputMapping__m_setGameKey_1__pO(this int64, p_gameKey int64) int64 {
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
        GameInputMapping__uset_gameKey(this, l_gameKey)
    return 0
    return 0
}
func GameInputMapping__m_getGameKey_0(this int64) int64 {
        return GameInputMapping__uget_gameKey(this)
    return 0
    return 0
}
func GameInputMapping__m_setName_1__pS(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
        GameInputMapping__uset_name(this, l_name)
    return 0
    return 0
}
func GameInputMapping__m_getName_0(this int64) int64 {
        return GameInputMapping__uget_name(this)
    return 0
    return 0
}

