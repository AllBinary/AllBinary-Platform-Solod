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

// jclass NoPlayerGameInput extends PlayerGameInput
var NoPlayerGameInput__sinit int64 = 0
var NoPlayerGameInput__sv_SINGLETON int64 = 0
func NoPlayerGameInput__sget_SINGLETON() int64 {
    NoPlayerGameInput__clinit()
    return NoPlayerGameInput__sv_SINGLETON
    return 0
}
func NoPlayerGameInput__sset_SINGLETON(v int64) int64 {
    NoPlayerGameInput__clinit()
    NoPlayerGameInput__sv_SINGLETON = v
    return v
    return 0
}
func NoPlayerGameInput__clinit() int64 {
    if (NoPlayerGameInput__sinit != 0) {
        return 0
    }
    NoPlayerGameInput__sinit = 1
    PlayerGameInput__clinit()
    NoPlayerGameInput__sv_SINGLETON = NoPlayerGameInput__new_0()
    return 0
    return 0
}
func NoPlayerGameInput__initFields(this int64) int64 {
    return 0
    return 0
}
func NoPlayerGameInput__s_getInstance_0() int64 {
    NoPlayerGameInput__clinit()
        return NoPlayerGameInput__sget_SINGLETON()
    return 0
    return 0
}
func NoPlayerGameInput__init_0(this int64) int64 {
        PlayerGameInput__init_3(this, BasicArrayListD__new_0(), BasicArrayListD__new_0(), (-1))
        if (jexc != 0) {
    return 0
    }
        NoPlayerGameInput__initFields(this)
    return 0
    return 0
}
func NoPlayerGameInput__new_0() int64 {
    NoPlayerGameInput__clinit()
    var this int64 = jnew(jcid_NoPlayerGameInput, jsize_NoPlayerGameInput)
    _ = this
    NoPlayerGameInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoPlayerGameInput__m_onDownGameKeyEvent_1__pO(this int64, p_gameKeyEvent int64) int64 {
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
    return 0
    return 0
}
func NoPlayerGameInput__m_onUpGameKeyEvent_1__pO(this int64, p_gameKeyEvent int64) int64 {
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
    return 0
    return 0
}

