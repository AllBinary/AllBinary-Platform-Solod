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

// jclass ScrollMapDownGameInputProcessor extends ScrollMapGameInputProcessor
var ScrollMapDownGameInputProcessor__sinit int64 = 0
func ScrollMapDownGameInputProcessor__clinit() int64 {
    if (ScrollMapDownGameInputProcessor__sinit != 0) {
        return 0
    }
    ScrollMapDownGameInputProcessor__sinit = 1
    ScrollMapGameInputProcessor__clinit()
    return 0
    return 0
}
func ScrollMapDownGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollMapDownGameInputProcessor__init_1(this int64, p_scrollMapPlayerGameInput int64) int64 {
    var l_scrollMapPlayerGameInput int64 = p_scrollMapPlayerGameInput
    _ = l_scrollMapPlayerGameInput
        ScrollMapGameInputProcessor__init_1(this, l_scrollMapPlayerGameInput)
        if (jexc != 0) {
    return 0
    }
        ScrollMapDownGameInputProcessor__initFields(this)
    return 0
    return 0
}
func ScrollMapDownGameInputProcessor__new_1(p_scrollMapPlayerGameInput int64) int64 {
    ScrollMapDownGameInputProcessor__clinit()
    var this int64 = jnew(jcid_ScrollMapDownGameInputProcessor, jsize_ScrollMapDownGameInputProcessor)
    _ = this
    ScrollMapDownGameInputProcessor__init_1(this, p_scrollMapPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollMapDownGameInputProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_down_0(ScrollMapDownGameInputProcessor__uget_scrollMapPlayerGameInput(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

