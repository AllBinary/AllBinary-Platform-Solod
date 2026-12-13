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
// jpackage org.allbinary.game.state

// jclass GameState extends Object
// jfield GameState name
var GameState__sinit int64 = 0
func GameState__clinit() int64 {
    if (GameState__sinit != 0) {
        return 0
    }
    GameState__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameState__initFields(this int64) int64 {
    return 0
    return 0
}
func GameState__init_2(this int64, p_name int64, p_state int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_state int64 = p_state
    _ = l_state
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameState__initFields(this)
        GameState__uset_name(this, l_name)
    return 0
    return 0
}
func GameState__new_2(p_name int64, p_state int64) int64 {
    GameState__clinit()
    var this int64 = jnew(jcid_GameState, jsize_GameState)
    _ = this
    GameState__init_2(this, p_name, p_state)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameState__m_toString_0(this int64) int64 {
        return GameState__uget_name(this)
    return 0
    return 0
}

