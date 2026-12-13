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

// jclass GameScrollMenuPaintable extends BasicGameDemoPaintable implements ColorChangeListener
var GameScrollMenuPaintable__sinit int64 = 0
func GameScrollMenuPaintable__clinit() int64 {
    if (GameScrollMenuPaintable__sinit != 0) {
        return 0
    }
    GameScrollMenuPaintable__sinit = 1
    BasicGameDemoPaintable__clinit()
    return 0
    return 0
}
func GameScrollMenuPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func GameScrollMenuPaintable__init_4(this int64, p_mainDemoStatePaintable int64, p_ownershipPaintable int64, p_helpPaintableInterface int64, p_basicColor int64) int64 {
    var l_mainDemoStatePaintable int64 = p_mainDemoStatePaintable
    _ = l_mainDemoStatePaintable
    var l_ownershipPaintable int64 = p_ownershipPaintable
    _ = l_ownershipPaintable
    var l_helpPaintableInterface int64 = p_helpPaintableInterface
    _ = l_helpPaintableInterface
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        BasicGameDemoPaintable__init_3(this, l_mainDemoStatePaintable, l_ownershipPaintable, l_helpPaintableInterface)
        if (jexc != 0) {
    return 0
    }
        GameScrollMenuPaintable__initFields(this)
        jm_setColor_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerInterface_1__hO(ColorChangeEventHandler__s_getInstance_0(), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameScrollMenuPaintable__new_4(p_mainDemoStatePaintable int64, p_ownershipPaintable int64, p_helpPaintableInterface int64, p_basicColor int64) int64 {
    GameScrollMenuPaintable__clinit()
    var this int64 = jnew(jcid_GameScrollMenuPaintable, jsize_GameScrollMenuPaintable)
    _ = this
    GameScrollMenuPaintable__init_4(this, p_mainDemoStatePaintable, p_ownershipPaintable, p_helpPaintableInterface, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameScrollMenuPaintable__m_setState_1__pI(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
        jm_setCurrentStatePaintable_1__hU(this, jm_getMainDemoStatePaintable_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameScrollMenuPaintable__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    return 0
    return 0
}
func GameScrollMenuPaintable__m_setColor_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        var l_mainGameDemoStatePaintable int64 = jm_getMainDemoStatePaintable_0(this)
        _ = l_mainGameDemoStatePaintable
        if (jexc != 0) {
    return 0
    }
        var l_formPaintable int64 = jm_getMenuPaintableInterface_0(l_mainGameDemoStatePaintable)
        _ = l_formPaintable
        if (jexc != 0) {
    return 0
    }
        var l_scrollSelectionForm int64 = jm_getForm_0(l_formPaintable)
        _ = l_scrollSelectionForm
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(jm_getOwnershipPaintableInterface_0(l_mainGameDemoStatePaintable), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setButtonBasicColor_1__hO__xBasicColor(l_scrollSelectionForm, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        var l_item int64 = 0
        _ = l_item
        var l_stringComponent int64 = 0
        _ = l_stringComponent
        {
            var l_index int64 = ji(jm_size_0(l_scrollSelectionForm) - 1)
        _ = l_index
            var jfirst_N74595 bool = true
_ = jfirst_N74595
            for {
                if (!jfirst_N74595) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N74595 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_item = jm_get_1__hI(l_scrollSelectionForm, l_index)
            if (jexc != 0) {
    break
    }
            l_stringComponent = jm_getLabelStringComponent_0(l_item)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_stringComponent != 0)) {
                jm_setForegroundBasicColor_1__hO__xBasicColor(l_stringComponent, l_basicColor)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

