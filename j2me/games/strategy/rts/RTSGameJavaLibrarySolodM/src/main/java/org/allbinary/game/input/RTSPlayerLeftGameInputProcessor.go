// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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

// jclass RTSPlayerLeftGameInputProcessor extends RTSPlayerGameInputProcessor
var RTSPlayerLeftGameInputProcessor__sinit int64 = 0
func RTSPlayerLeftGameInputProcessor__clinit() int64 {
    if (RTSPlayerLeftGameInputProcessor__sinit != 0) {
        return 0
    }
    RTSPlayerLeftGameInputProcessor__sinit = 1
    RTSPlayerGameInputProcessor__clinit()
    return 0
    return 0
}
func RTSPlayerLeftGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func RTSPlayerLeftGameInputProcessor__init_1(this int64, p_rtsPlayerGameInput int64) int64 {
    var l_rtsPlayerGameInput int64 = p_rtsPlayerGameInput
    _ = l_rtsPlayerGameInput
        RTSPlayerGameInputProcessor__init_1(this, l_rtsPlayerGameInput)
        if (jexc != 0) {
    return 0
    }
        RTSPlayerLeftGameInputProcessor__initFields(this)
    return 0
    return 0
}
func RTSPlayerLeftGameInputProcessor__new_1(p_rtsPlayerGameInput int64) int64 {
    RTSPlayerLeftGameInputProcessor__clinit()
    var this int64 = jnew(jcid_RTSPlayerLeftGameInputProcessor, jsize_RTSPlayerLeftGameInputProcessor)
    _ = this
    RTSPlayerLeftGameInputProcessor__init_1(this, p_rtsPlayerGameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSPlayerLeftGameInputProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_left_0(RTSPlayerLeftGameInputProcessor__uget_rtsPlayerGameInput(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

