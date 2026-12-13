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

// jclass BaseMenuBehavior extends Object
var BaseMenuBehavior__sinit int64 = 0
var BaseMenuBehavior__sv_instance int64 = 0
func BaseMenuBehavior__sget_instance() int64 {
    BaseMenuBehavior__clinit()
    return BaseMenuBehavior__sv_instance
    return 0
}
func BaseMenuBehavior__sset_instance(v int64) int64 {
    BaseMenuBehavior__clinit()
    BaseMenuBehavior__sv_instance = v
    return v
    return 0
}
func BaseMenuBehavior__clinit() int64 {
    if (BaseMenuBehavior__sinit != 0) {
        return 0
    }
    BaseMenuBehavior__sinit = 1
    Object__clinit()
    BaseMenuBehavior__sv_instance = BaseMenuBehavior__new_0()
    return 0
    return 0
}
func BaseMenuBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func BaseMenuBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BaseMenuBehavior__initFields(this)
    return 0
}
func BaseMenuBehavior__new_0() int64 {
    BaseMenuBehavior__clinit()
    var this int64 = jnew(jcid_BaseMenuBehavior, jsize_BaseMenuBehavior)
    _ = this
    BaseMenuBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseMenuBehavior__s_getInstance_0() int64 {
    BaseMenuBehavior__clinit()
        return BaseMenuBehavior__sget_instance()
    return 0
    return 0
}
func BaseMenuBehavior__m_onDisplayChangeEvent_2__pOO(this int64, p_allBinaryGameCanvas int64, p_displayChangeEvent int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    var l_displayChangeEvent int64 = p_displayChangeEvent
    _ = l_displayChangeEvent
    return 0
    return 0
}
func BaseMenuBehavior__m_initSpecialPaint_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_setNonBotPaintableP_1__hU(l_allBinaryGameCanvas, NullPaintable__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseMenuBehavior__m_initMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    return 0
    return 0
}
func BaseMenuBehavior__m_updateMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    return 0
    return 0
}
func BaseMenuBehavior__m_popupMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    return 0
    return 0
}
func BaseMenuBehavior__m_closeMenu_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    return 0
    return 0
}

