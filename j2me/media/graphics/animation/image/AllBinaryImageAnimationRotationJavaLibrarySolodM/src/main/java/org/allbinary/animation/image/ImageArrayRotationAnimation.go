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
// jpackage org.allbinary.animation.image

// jclass ImageArrayRotationAnimation extends ImageArrayBaseRotationAnimation
// jfield ImageArrayRotationAnimation expectedTotalFrames
var ImageArrayRotationAnimation__sinit int64 = 0
func ImageArrayRotationAnimation__clinit() int64 {
    if (ImageArrayRotationAnimation__sinit != 0) {
        return 0
    }
    ImageArrayRotationAnimation__sinit = 1
    ImageArrayBaseRotationAnimation__clinit()
    return 0
    return 0
}
func ImageArrayRotationAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageArrayRotationAnimation__s_createAnimation_2__pOO(p_anyType int64, p_animationBehavior int64) int64 {
    ImageArrayRotationAnimation__clinit()
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        var l_imageRotationAnimationInfo int64 = l_anyType
        _ = l_imageRotationAnimationInfo
        return ImageArrayRotationAnimation__new_4(jm_getImageArray_0(l_imageRotationAnimationInfo), jm_getAngleInfoP_0(l_imageRotationAnimationInfo), jm_getTotalAngle_0(l_imageRotationAnimationInfo), l_animationBehavior)
    return 0
    return 0
}
func ImageArrayRotationAnimation__init_4(this int64, p_imageArray int64, p_angleInfo int64, p_totalAngle int64, p_animationBehavior int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        ImageArrayBaseRotationAnimation__init_3(this, l_imageArray, l_angleInfo, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        ImageArrayRotationAnimation__initFields(this)
        jm_initImageArray_3__hAOI(this, l_imageArray, l_angleInfo, l_totalAngle)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayRotationAnimation__new_4(p_imageArray int64, p_angleInfo int64, p_totalAngle int64, p_animationBehavior int64) int64 {
    ImageArrayRotationAnimation__clinit()
    var this int64 = jnew(jcid_ImageArrayRotationAnimation, jsize_ImageArrayRotationAnimation)
    _ = this
    ImageArrayRotationAnimation__init_4(this, p_imageArray, p_angleInfo, p_totalAngle, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageArrayRotationAnimation__m_initImageArray_3__pAOI(this int64, p_imageArray int64, p_angleInfo int64, p_totalAngle int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        ImageArrayRotationAnimation__uset_expectedTotalFrames(this, jidiv(l_totalAngle, jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(ImageArrayRotationAnimation__uget_angleInfo(this)))))
        if (jexc != 0) {
    return 0
    }
        jm_adjustAngle_1__hI(ImageArrayRotationAnimation__uget_angleInfo(this), 0)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(ImageArrayRotationAnimation__uget_expectedTotalFrames(this) != jm_getSize_0(this))) {
            jthrow(Exception__new_1(jr_literal(&jls_c0d295f236f7, "Wrong Number of Frames")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ImageArrayRotationAnimation__m_setImageArray_1__pA(this int64, p_imageArray int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
        ImageArrayBaseRotationAnimation__m_setImageArray_1__hA(this, l_imageArray)
        if (jexc != 0) {
    return 0
    }
        jm_adjustAngle_1__hI(ImageArrayRotationAnimation__uget_angleInfo(this), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_c0d295f236f7 int64 = 0

