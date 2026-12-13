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
// jpackage org.allbinary.animation.image.sprite

// jclass AdjustedSpriteIndexedAnimation extends SpriteIndexedAnimation
// jfield AdjustedSpriteIndexedAnimation dx dy
var AdjustedSpriteIndexedAnimation__sinit int64 = 0
func AdjustedSpriteIndexedAnimation__clinit() int64 {
    if (AdjustedSpriteIndexedAnimation__sinit != 0) {
        return 0
    }
    AdjustedSpriteIndexedAnimation__sinit = 1
    SpriteIndexedAnimation__clinit()
    return 0
    return 0
}
func AdjustedSpriteIndexedAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func AdjustedSpriteIndexedAnimation__init_6(this int64, p_sprite int64, p_image int64, p_basicColorArray int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
    var l_sprite int64 = p_sprite
    _ = l_sprite
    var l_image int64 = p_image
    _ = l_image
    var l_basicColorArray int64 = p_basicColorArray
    _ = l_basicColorArray
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        SpriteIndexedAnimation__init_4(this, l_sprite, l_image, l_basicColorArray, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        AdjustedSpriteIndexedAnimation__initFields(this)
        AdjustedSpriteIndexedAnimation__uset_dx(this, l_dx)
        AdjustedSpriteIndexedAnimation__uset_dy(this, l_dy)
    return 0
    return 0
}
func AdjustedSpriteIndexedAnimation__new_6(p_sprite int64, p_image int64, p_basicColorArray int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
    AdjustedSpriteIndexedAnimation__clinit()
    var this int64 = jnew(jcid_AdjustedSpriteIndexedAnimation, jsize_AdjustedSpriteIndexedAnimation)
    _ = this
    AdjustedSpriteIndexedAnimation__init_6(this, p_sprite, p_image, p_basicColorArray, p_dx, p_dy, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdjustedSpriteIndexedAnimation__m_paintFrame_4__pOIII(this int64, p_graphics int64, p_frame int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_frame int64 = p_frame
    _ = l_frame
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setFrame_1__hI(this, l_frame)
        if (jexc != 0) {
    return 0
    }
        jm_setPosition_2__hII(AdjustedSpriteIndexedAnimation__uget_sprite(this), ji(l_x + AdjustedSpriteIndexedAnimation__uget_dx(this)), ji(l_y + AdjustedSpriteIndexedAnimation__uget_dy(this)))
        if (jexc != 0) {
    return 0
    }
        SpriteIndexedAnimation__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdjustedSpriteIndexedAnimation__m_paintXY_3__pOII(this int64, p_g int64, p_x int64, p_y int64) int64 {
    var l_g int64 = p_g
    _ = l_g
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setPosition_2__hII(AdjustedSpriteIndexedAnimation__uget_sprite(this), ji(l_x + AdjustedSpriteIndexedAnimation__uget_dx(this)), ji(l_y + AdjustedSpriteIndexedAnimation__uget_dy(this)))
        if (jexc != 0) {
    return 0
    }
        SpriteIndexedAnimation__m_paint_1__hO__xGraphics(this, l_g)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AdjustedSpriteIndexedAnimation__m_paint_1__pO(this int64, p_g int64) int64 {
    var l_g int64 = p_g
    _ = l_g
        jm_setPosition_2__hII(AdjustedSpriteIndexedAnimation__uget_sprite(this), AdjustedSpriteIndexedAnimation__uget_dx(this), AdjustedSpriteIndexedAnimation__uget_dy(this))
        if (jexc != 0) {
    return 0
    }
        SpriteIndexedAnimation__m_paint_1__hO__xGraphics(this, l_g)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

