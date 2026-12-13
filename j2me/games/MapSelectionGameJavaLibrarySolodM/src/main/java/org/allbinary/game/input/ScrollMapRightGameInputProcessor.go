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

// jclass ScrollMapRightGameInputProcessor extends ScrollMapGameInputProcessor
var ScrollMapRightGameInputProcessor__sinit int64 = 0
func ScrollMapRightGameInputProcessor__clinit() int64 {
    if (ScrollMapRightGameInputProcessor__sinit != 0) {
        return 0
    }
    ScrollMapRightGameInputProcessor__sinit = 1
    ScrollMapGameInputProcessor__clinit()
    return 0
    return 0
}
func ScrollMapRightGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollMapRightGameInputProcessor__init_1(this int64, p_scrollMapPlayerGameInput int64) int64 {
    var l_scrollMapPlayerGameInput int64 = p_scrollMapPlayerGameInput
    _ = l_scrollMapPlayerGameInput
        ScrollMapGameInputProcessor__init_1(this, l_scrollMapPlayerGameInput)
        if (jexc != 0) {
    return 0
    }
        ScrollMapRightGameInputProcessor__initFields(this)
    return 0
    return 0
}
func ScrollMapRightGameInputProcessor__new_1(p_scrollMapPlayerGameInput int64) int64 {
    ScrollMapRightGameInputProcessor__clinit()
    var this int64 = jnew(jcid_ScrollMapRightGameInputProcessor, jsize_ScrollMapRightGameInputProcessor)
    _ = this
    ScrollMapRightGameInputProcessor__init_1(this, p_scrollMapPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollMapRightGameInputProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_right_0(ScrollMapRightGameInputProcessor__uget_scrollMapPlayerGameInput(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

