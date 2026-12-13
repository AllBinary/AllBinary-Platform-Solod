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
// jpackage org.allbinary.game.ag.ai

// jclass ScrollOverAllowOutsideAtEndAI extends BasicAI
var ScrollOverAllowOutsideAtEndAI__sinit int64 = 0
func ScrollOverAllowOutsideAtEndAI__clinit() int64 {
    if (ScrollOverAllowOutsideAtEndAI__sinit != 0) {
        return 0
    }
    ScrollOverAllowOutsideAtEndAI__sinit = 1
    BasicAI__clinit()
    return 0
    return 0
}
func ScrollOverAllowOutsideAtEndAI__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollOverAllowOutsideAtEndAI__init_2(this int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        BasicAI__init_2(this, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        ScrollOverAllowOutsideAtEndAI__initFields(this)
    return 0
    return 0
}
func ScrollOverAllowOutsideAtEndAI__new_2(p_ownerLayerInterface int64, p_gameInput int64) int64 {
    ScrollOverAllowOutsideAtEndAI__clinit()
    var this int64 = jnew(jcid_ScrollOverAllowOutsideAtEndAI, jsize_ScrollOverAllowOutsideAtEndAI)
    _ = this
    ScrollOverAllowOutsideAtEndAI__init_2(this, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollOverAllowOutsideAtEndAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        var l_ownerLayerInterface int64 = jm_getOwnerLayerInterface_0(this)
        _ = l_ownerLayerInterface
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = jm_getXP_0(l_ownerLayerInterface)
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getYP_0(l_ownerLayerInterface)
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_width int64 = jm_getWidth_0(l_ownerLayerInterface)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getHeight_0(l_ownerLayerInterface)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_x > jm_getLastWidth_0(l_displayInfo))) {
            jm_setPosition_3__hIII(l_ownerLayerInterface, ji(0 - l_width), l_y, jm_getZP_0(l_ownerLayerInterface))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_y > jm_getLastHeight_0(l_displayInfo))) {
            jm_setPosition_3__hIII(l_ownerLayerInterface, l_x, ji(0 - l_height), jm_getZP_0(l_ownerLayerInterface))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_x < ji(0 - l_width))) {
            jm_setPosition_3__hIII(l_ownerLayerInterface, ji(jm_getLastWidth_0(l_displayInfo) + l_width), l_y, jm_getZP_0(l_ownerLayerInterface))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(l_y < ji(0 - l_height))) {
            jm_setPosition_3__hIII(l_ownerLayerInterface, l_x, ji(jm_getLastHeight_0(l_displayInfo) + l_height), jm_getZP_0(l_ownerLayerInterface))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

