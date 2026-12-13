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
// jpackage org.allbinary.animation.image

// jclass AdjustedImageAnimation extends ImageAnimation
// jfield AdjustedImageAnimation dx dy
var AdjustedImageAnimation__sinit int64 = 0
func AdjustedImageAnimation__clinit() int64 {
    if (AdjustedImageAnimation__sinit != 0) {
        return 0
    }
    AdjustedImageAnimation__sinit = 1
    ImageAnimation__clinit()
    return 0
    return 0
}
func AdjustedImageAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func AdjustedImageAnimation__init_4(this int64, p_image int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        ImageAnimation__init_2(this, l_image, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        AdjustedImageAnimation__initFields(this)
        jm_init_2__hII(this, l_dx, l_dy)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdjustedImageAnimation__new_4(p_image int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
    AdjustedImageAnimation__clinit()
    var this int64 = jnew(jcid_AdjustedImageAnimation, jsize_AdjustedImageAnimation)
    _ = this
    AdjustedImageAnimation__init_4(this, p_image, p_dx, p_dy, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdjustedImageAnimation__m_init_2__pII(this int64, p_dx int64, p_dy int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        jm_setDx_1__hI(this, l_dx)
        if (jexc != 0) {
    return 0
    }
        jm_setDy_1__hI(this, l_dy)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdjustedImageAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        ImageAnimation__m_paintXY_3__hOII__xGraphics_int_int(this, l_graphics, ji(l_x + AdjustedImageAnimation__uget_dx(this)), ji(l_y + AdjustedImageAnimation__uget_dy(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdjustedImageAnimation__m_setDx_1__pI(this int64, p_dx int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
        AdjustedImageAnimation__uset_dx(this, l_dx)
    return 0
    return 0
}
func AdjustedImageAnimation__m_getDx_0(this int64) int64 {
        return AdjustedImageAnimation__uget_dx(this)
    return 0
    return 0
}
func AdjustedImageAnimation__m_setDy_1__pI(this int64, p_dy int64) int64 {
    var l_dy int64 = p_dy
    _ = l_dy
        AdjustedImageAnimation__uset_dy(this, l_dy)
    return 0
    return 0
}
func AdjustedImageAnimation__m_getDy_0(this int64) int64 {
        return AdjustedImageAnimation__uget_dy(this)
    return 0
    return 0
}

