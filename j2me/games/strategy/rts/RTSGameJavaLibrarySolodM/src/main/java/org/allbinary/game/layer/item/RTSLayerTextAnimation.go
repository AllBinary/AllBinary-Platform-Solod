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
// jpackage org.allbinary.game.layer.item

// jclass RTSLayerTextAnimation extends Animation implements UpdateMyFontInterface
// jfield RTSLayerTextAnimation image text myFontProcessor fontHeight
var RTSLayerTextAnimation__sinit int64 = 0
func RTSLayerTextAnimation__clinit() int64 {
    if (RTSLayerTextAnimation__sinit != 0) {
        return 0
    }
    RTSLayerTextAnimation__sinit = 1
    Animation__clinit()
    return 0
    return 0
}
func RTSLayerTextAnimation__initFields(this int64) int64 {
    RTSLayerTextAnimation__uset_myFontProcessor(this, UpdateMyFontProcessor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    RTSLayerTextAnimation__uset_fontHeight(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayerTextAnimation__init_2(this int64, p_text int64, p_image int64) int64 {
    var l_text int64 = p_text
    _ = l_text
    var l_image int64 = p_image
    _ = l_image
    Animation__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RTSLayerTextAnimation__initFields(this)
        RTSLayerTextAnimation__uset_text(this, l_text)
        RTSLayerTextAnimation__uset_image(this, l_image)
    return 0
    return 0
}
func RTSLayerTextAnimation__new_2(p_text int64, p_image int64) int64 {
    RTSLayerTextAnimation__clinit()
    var this int64 = jnew(jcid_RTSLayerTextAnimation, jsize_RTSLayerTextAnimation)
    _ = this
    RTSLayerTextAnimation__init_2(this, p_text, p_image)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayerTextAnimation__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        RTSLayerTextAnimation__uset_fontHeight(this, jm_getHeight_0(l_font))
        if (jexc != 0) {
    return 0
    }
        RTSLayerTextAnimation__uset_myFontProcessor(this, MyFontProcessor__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerTextAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_process_1__hO__xGraphics(RTSLayerTextAnimation__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        Animation__m_paintXY_3__hOII__xGraphics_int_int(this, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        var l_adjustedCostY int64 = ji(jm_getHeight_0(RTSLayerTextAnimation__uget_image(this)) - RTSLayerTextAnimation__uget_fontHeight(this))
        _ = l_adjustedCostY
        if (jexc != 0) {
    return 0
    }
        jm_drawString_4__hSIII(l_graphics, RTSLayerTextAnimation__uget_text(this), l_x, ji(l_y + l_adjustedCostY), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

