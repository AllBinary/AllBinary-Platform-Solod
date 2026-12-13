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
// jpackage org.allbinary.animation.vector

// jclass RectangleAdjustedAnimation extends Animation implements ColorCompositeInterface
// jfield RectangleAdjustedAnimation width height offsetX offsetY
var RectangleAdjustedAnimation__sinit int64 = 0
func RectangleAdjustedAnimation__clinit() int64 {
    if (RectangleAdjustedAnimation__sinit != 0) {
        return 0
    }
    RectangleAdjustedAnimation__sinit = 1
    Animation__clinit()
    return 0
    return 0
}
func RectangleAdjustedAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func RectangleAdjustedAnimation__init_5(this int64, p_width int64, p_height int64, p_offsetX int64, p_offsetY int64, p_basicColor int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_offsetX int64 = p_offsetX
    _ = l_offsetX
    var l_offsetY int64 = p_offsetY
    _ = l_offsetY
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    Animation__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RectangleAdjustedAnimation__initFields(this)
        RectangleAdjustedAnimation__uset_width(this, l_width)
        RectangleAdjustedAnimation__uset_height(this, l_height)
        RectangleAdjustedAnimation__uset_offsetX(this, l_offsetX)
        RectangleAdjustedAnimation__uset_offsetY(this, l_offsetY)
        jm_setBasicColorP_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RectangleAdjustedAnimation__new_5(p_width int64, p_height int64, p_offsetX int64, p_offsetY int64, p_basicColor int64) int64 {
    RectangleAdjustedAnimation__clinit()
    var this int64 = jnew(jcid_RectangleAdjustedAnimation, jsize_RectangleAdjustedAnimation)
    _ = this
    RectangleAdjustedAnimation__init_5(this, p_width, p_height, p_offsetX, p_offsetY, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RectangleAdjustedAnimation__m_nextFrame_0(this int64) int64 {
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setBasicColorP3_3__hOOI(RectangleAdjustedAnimation__uget_basicSetColorUtil(this), l_graphics, jm_getBasicColorP_0(this), jm_getColor_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_drawRect_4__hIIII(l_graphics, ji(l_x + RectangleAdjustedAnimation__uget_offsetX(this)), ji(l_y + RectangleAdjustedAnimation__uget_offsetY(this)), RectangleAdjustedAnimation__uget_width(this), RectangleAdjustedAnimation__uget_height(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_setWidth_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        RectangleAdjustedAnimation__uset_width(this, l_width)
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_setHeight_1__pI(this int64, p_height int64) int64 {
    var l_height int64 = p_height
    _ = l_height
        RectangleAdjustedAnimation__uset_height(this, l_height)
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_setOffsetX_1__pI(this int64, p_offsetX int64) int64 {
    var l_offsetX int64 = p_offsetX
    _ = l_offsetX
        RectangleAdjustedAnimation__uset_offsetX(this, l_offsetX)
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_setOffsetY_1__pI(this int64, p_offsetY int64) int64 {
    var l_offsetY int64 = p_offsetY
    _ = l_offsetY
        RectangleAdjustedAnimation__uset_offsetY(this, l_offsetY)
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_getBasicColorP_0(this int64) int64 {
        return Animation__m_getBasicColorP_0(this)
    return 0
    return 0
}
func RectangleAdjustedAnimation__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        Animation__m_setBasicColorP_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

