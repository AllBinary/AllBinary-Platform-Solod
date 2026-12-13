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

// jclass ScrollMapGameInputProcessor extends GameInputProcessor
// jfield ScrollMapGameInputProcessor scrollMapPlayerGameInput
var ScrollMapGameInputProcessor__sinit int64 = 0
func ScrollMapGameInputProcessor__clinit() int64 {
    if (ScrollMapGameInputProcessor__sinit != 0) {
        return 0
    }
    ScrollMapGameInputProcessor__sinit = 1
    GameInputProcessor__clinit()
    return 0
    return 0
}
func ScrollMapGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollMapGameInputProcessor__init_1(this int64, p_scrollMapPlayerGameInput int64) int64 {
    var l_scrollMapPlayerGameInput int64 = p_scrollMapPlayerGameInput
    _ = l_scrollMapPlayerGameInput
    GameInputProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScrollMapGameInputProcessor__initFields(this)
        ScrollMapGameInputProcessor__uset_scrollMapPlayerGameInput(this, l_scrollMapPlayerGameInput)
    return 0
    return 0
}
func ScrollMapGameInputProcessor__new_1(p_scrollMapPlayerGameInput int64) int64 {
    ScrollMapGameInputProcessor__clinit()
    var this int64 = jnew(jcid_ScrollMapGameInputProcessor, jsize_ScrollMapGameInputProcessor)
    _ = this
    ScrollMapGameInputProcessor__init_1(this, p_scrollMapPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

