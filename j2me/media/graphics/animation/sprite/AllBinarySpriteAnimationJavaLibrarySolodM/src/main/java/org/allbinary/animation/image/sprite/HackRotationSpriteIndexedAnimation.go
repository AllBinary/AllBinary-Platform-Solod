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

// jclass HackRotationSpriteIndexedAnimation extends RotationAnimation
// jfield HackRotationSpriteIndexedAnimation sprite image
var HackRotationSpriteIndexedAnimation__sinit int64 = 0
func HackRotationSpriteIndexedAnimation__clinit() int64 {
    if (HackRotationSpriteIndexedAnimation__sinit != 0) {
        return 0
    }
    HackRotationSpriteIndexedAnimation__sinit = 1
    RotationAnimation__clinit()
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__init_4(this int64, p_sprite int64, p_image int64, p_angleInfo int64, p_animationBehavior int64) int64 {
    var l_sprite int64 = p_sprite
    _ = l_sprite
    var l_image int64 = p_image
    _ = l_image
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        RotationAnimation__init_3(this, l_angleInfo, CircularIndexUtil__s_createInstance_1__hI(jidiv(360, jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(l_angleInfo)))), l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        HackRotationSpriteIndexedAnimation__initFields(this)
        HackRotationSpriteIndexedAnimation__uset_sprite(this, l_sprite)
        HackRotationSpriteIndexedAnimation__uset_image(this, l_image)
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__new_4(p_sprite int64, p_image int64, p_angleInfo int64, p_animationBehavior int64) int64 {
    HackRotationSpriteIndexedAnimation__clinit()
    var this int64 = jnew(jcid_HackRotationSpriteIndexedAnimation, jsize_HackRotationSpriteIndexedAnimation)
    _ = this
    HackRotationSpriteIndexedAnimation__init_4(this, p_sprite, p_image, p_angleInfo, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HackRotationSpriteIndexedAnimation__m_getAnimationSize_0(this int64) int64 {
        return jm_getSize_0(this)
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_paintFrame_4__pOIII(this int64, p_g int64, p_frame int64, p_x int64, p_y int64) int64 {
    var l_g int64 = p_g
    _ = l_g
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
        jm_paintXY_3__hOII__xGraphics_int_int(this, l_g, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_paintXY_3__pOII(this int64, p_g int64, p_x int64, p_y int64) int64 {
    var l_g int64 = p_g
    _ = l_g
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setPosition_2__hII(HackRotationSpriteIndexedAnimation__uget_sprite(this), l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(this, l_g)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_paint_1__pO(this int64, p_g int64) int64 {
    var l_g int64 = p_g
    _ = l_g
        jm_paint_1__hO__xGraphics(HackRotationSpriteIndexedAnimation__uget_sprite(this), l_g)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_nextRotation_0(this int64) int64 {
        jm_nextFrame_0(HackRotationSpriteIndexedAnimation__uget_sprite(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_previousRotation_0(this int64) int64 {
        jm_prevFrame_0(HackRotationSpriteIndexedAnimation__uget_sprite(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_getSize_0(this int64) int64 {
        return jm_getRawFrameCount_0(HackRotationSpriteIndexedAnimation__uget_sprite(this))
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_setFrame_1__pI(this int64, p_frame int64) int64 {
    var l_frame int64 = p_frame
    _ = l_frame
        jm_setFrame_1__hI(HackRotationSpriteIndexedAnimation__uget_sprite(this), l_frame)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_getFrame_0(this int64) int64 {
        return jm_getFrame_0(HackRotationSpriteIndexedAnimation__uget_sprite(this))
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_setSequence_1__pA(this int64, p_sequence int64) int64 {
    var l_sequence int64 = p_sequence
    _ = l_sequence
    return 0
    return 0
}
func HackRotationSpriteIndexedAnimation__m_getSequence_0(this int64) int64 {
        return PrimitiveIntUtil__s_getArrayInstance_0()
    return 0
    return 0
}

