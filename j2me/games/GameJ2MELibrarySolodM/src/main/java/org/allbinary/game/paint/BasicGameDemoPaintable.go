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
// jpackage org.allbinary.game.paint

// jclass BasicGameDemoPaintable extends StatePaintable
// jfield BasicGameDemoPaintable mainDemoStatePaintable ownershipPaintable helpPaintableInterface currentStatePaintable
var BasicGameDemoPaintable__sinit int64 = 0
func BasicGameDemoPaintable__clinit() int64 {
    if (BasicGameDemoPaintable__sinit != 0) {
        return 0
    }
    BasicGameDemoPaintable__sinit = 1
    StatePaintable__clinit()
    return 0
    return 0
}
func BasicGameDemoPaintable__initFields(this int64) int64 {
    BasicGameDemoPaintable__uset_currentStatePaintable(this, NullPaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGameDemoPaintable__init_3(this int64, p_mainDemoStatePaintable int64, p_ownershipPaintable int64, p_helpPaintableInterface int64) int64 {
    var l_mainDemoStatePaintable int64 = p_mainDemoStatePaintable
    _ = l_mainDemoStatePaintable
    var l_ownershipPaintable int64 = p_ownershipPaintable
    _ = l_ownershipPaintable
    var l_helpPaintableInterface int64 = p_helpPaintableInterface
    _ = l_helpPaintableInterface
    StatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicGameDemoPaintable__initFields(this)
        BasicGameDemoPaintable__uset_mainDemoStatePaintable(this, l_mainDemoStatePaintable)
        jm_setCurrentStatePaintable_1__hU(this, NullPaintable__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        BasicGameDemoPaintable__uset_ownershipPaintable(this, l_ownershipPaintable)
        BasicGameDemoPaintable__uset_helpPaintableInterface(this, l_helpPaintableInterface)
    return 0
    return 0
}
func BasicGameDemoPaintable__new_3(p_mainDemoStatePaintable int64, p_ownershipPaintable int64, p_helpPaintableInterface int64) int64 {
    BasicGameDemoPaintable__clinit()
    var this int64 = jnew(jcid_BasicGameDemoPaintable, jsize_BasicGameDemoPaintable)
    _ = this
    BasicGameDemoPaintable__init_3(this, p_mainDemoStatePaintable, p_ownershipPaintable, p_helpPaintableInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGameDemoPaintable__m_setState_1__pI(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
        if jt(jb(l_state == 0)) {
            jm_setCurrentStatePaintable_1__hO(this, jm_getMainDemoStatePaintable_0(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_state == 1)) {
            jm_setCurrentStatePaintable_1__hO(this, BasicGameDemoPaintable__uget_helpPaintableInterface(this))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setCurrentStatePaintable_1__hO(this, BasicGameDemoPaintable__uget_ownershipPaintable(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicGameDemoPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(jm_getCurrentStatePaintable_0(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGameDemoPaintable__m_getHelpPaintableInterface_0(this int64) int64 {
        return BasicGameDemoPaintable__uget_helpPaintableInterface(this)
    return 0
    return 0
}
func BasicGameDemoPaintable__m_setCurrentStatePaintable_1__pO(this int64, p_currentStatePaintable int64) int64 {
    var l_currentStatePaintable int64 = p_currentStatePaintable
    _ = l_currentStatePaintable
        BasicGameDemoPaintable__uset_currentStatePaintable(this, l_currentStatePaintable)
    return 0
    return 0
}
func BasicGameDemoPaintable__m_getCurrentStatePaintable_0(this int64) int64 {
        return BasicGameDemoPaintable__uget_currentStatePaintable(this)
    return 0
    return 0
}
func BasicGameDemoPaintable__m_getMainDemoStatePaintable_0(this int64) int64 {
        return BasicGameDemoPaintable__uget_mainDemoStatePaintable(this)
    return 0
    return 0
}

