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

// jclass InputProcessor extends Object
// jfield InputProcessor gameInputStrings
var InputProcessor__sinit int64 = 0
func InputProcessor__clinit() int64 {
    if (InputProcessor__sinit != 0) {
        return 0
    }
    InputProcessor__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func InputProcessor__initFields(this int64) int64 {
    InputProcessor__uset_gameInputStrings(this, GameInputStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InputProcessor__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return InputProcessor__initFields(this)
    return 0
}
func InputProcessor__new_0() int64 {
    InputProcessor__clinit()
    var this int64 = jnew(jcid_InputProcessor, jsize_InputProcessor)
    _ = this
    InputProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputProcessor__m_keyPressedByDevice_2__pII(this int64, p_keyCode int64, p_deviceId int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    return 0
    return 0
}
func InputProcessor__m_keyReleasedByDevice_3__pOII(this int64, p_canvas int64, p_keyCode int64, p_deviceId int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    return 0
    return 0
}

