// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.displayable.canvas

// jclass InGameMenuBehavior extends BaseMenuBehavior
var InGameMenuBehavior__sinit int64 = 0
var InGameMenuBehavior__sv_instanceC int64 = 0
func InGameMenuBehavior__sget_instanceC() int64 {
    InGameMenuBehavior__clinit()
    return InGameMenuBehavior__sv_instanceC
    return 0
}
func InGameMenuBehavior__sset_instanceC(v int64) int64 {
    InGameMenuBehavior__clinit()
    InGameMenuBehavior__sv_instanceC = v
    return v
    return 0
}
func InGameMenuBehavior__clinit() int64 {
    if (InGameMenuBehavior__sinit != 0) {
        return 0
    }
    InGameMenuBehavior__sinit = 1
    BaseMenuBehavior__clinit()
    InGameMenuBehavior__sv_instanceC = InGameMenuBehavior__new_0()
    return 0
    return 0
}
func InGameMenuBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func InGameMenuBehavior__init_0(this int64) int64 {
    BaseMenuBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return InGameMenuBehavior__initFields(this)
    return 0
}
func InGameMenuBehavior__new_0() int64 {
    InGameMenuBehavior__clinit()
    var this int64 = jnew(jcid_InGameMenuBehavior, jsize_InGameMenuBehavior)
    _ = this
    InGameMenuBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InGameMenuBehavior__s_getInstance_0() int64 {
    InGameMenuBehavior__clinit()
        return InGameMenuBehavior__sget_instanceC()
    return 0
    return 0
}
func InGameMenuBehavior__m_onDisplayChangeEvent_2__pOO(this int64, p_allBinaryGameCanvas int64, p_displayChangeEvent int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    var l_displayChangeEvent int64 = p_displayChangeEvent
    _ = l_displayChangeEvent
        jm_updateMenuFromEvent_1__hO__xDisplayChangeEvent(l_allBinaryGameCanvas, l_displayChangeEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameMenuBehavior__m_initSpecialPaint_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_setNonBotPaintableP_1__hO__xGameCanvasNonBotPaintable(l_allBinaryGameCanvas, GameCanvasNonBotPaintable__new_1(l_allBinaryGameCanvas))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameMenuBehavior__m_initMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_initMenu2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameMenuBehavior__m_updateMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_initMenu2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameMenuBehavior__m_popupMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_popupMenu2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InGameMenuBehavior__m_closeMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_closeMenu2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

