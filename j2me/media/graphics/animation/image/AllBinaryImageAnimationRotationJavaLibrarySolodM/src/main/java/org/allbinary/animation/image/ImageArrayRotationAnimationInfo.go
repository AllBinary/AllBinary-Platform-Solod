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

// jclass ImageArrayRotationAnimationInfo extends Object
// jfield ImageArrayRotationAnimationInfo imageArray angleIncrement totalAngle dx dy
var ImageArrayRotationAnimationInfo__sinit int64 = 0
func ImageArrayRotationAnimationInfo__clinit() int64 {
    if (ImageArrayRotationAnimationInfo__sinit != 0) {
        return 0
    }
    ImageArrayRotationAnimationInfo__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__init_5(this int64, p_imageArray int64, p_angleIncrement int64, p_totalAngle int64, p_dx int64, p_dy int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_angleIncrement int64 = p_angleIncrement
    _ = l_angleIncrement
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageArrayRotationAnimationInfo__initFields(this)
        ImageArrayRotationAnimationInfo__uset_imageArray(this, l_imageArray)
        ImageArrayRotationAnimationInfo__uset_angleIncrement(this, l_angleIncrement)
        ImageArrayRotationAnimationInfo__uset_totalAngle(this, l_totalAngle)
        ImageArrayRotationAnimationInfo__uset_dx(this, l_dx)
        ImageArrayRotationAnimationInfo__uset_dy(this, l_dy)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__new_5(p_imageArray int64, p_angleIncrement int64, p_totalAngle int64, p_dx int64, p_dy int64) int64 {
    ImageArrayRotationAnimationInfo__clinit()
    var this int64 = jnew(jcid_ImageArrayRotationAnimationInfo, jsize_ImageArrayRotationAnimationInfo)
    _ = this
    ImageArrayRotationAnimationInfo__init_5(this, p_imageArray, p_angleIncrement, p_totalAngle, p_dx, p_dy)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageArrayRotationAnimationInfo__m_setImageArray_1__pA(this int64, p_imageArray int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
        ImageArrayRotationAnimationInfo__uset_imageArray(this, l_imageArray)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_getImageArray_0(this int64) int64 {
        return ImageArrayRotationAnimationInfo__uget_imageArray(this)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_getAngleInfoP_0(this int64) int64 {
        return AngleInfo__s_getInstance_1__hI(jr_i16(ImageArrayRotationAnimationInfo__uget_angleIncrement(this)))
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_setTotalAngle_1__pI(this int64, p_totalAngle int64) int64 {
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        ImageArrayRotationAnimationInfo__uset_totalAngle(this, l_totalAngle)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_getTotalAngle_0(this int64) int64 {
        return ImageArrayRotationAnimationInfo__uget_totalAngle(this)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_setDx_1__pI(this int64, p_dx int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
        ImageArrayRotationAnimationInfo__uset_dx(this, l_dx)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_getDx_0(this int64) int64 {
        return ImageArrayRotationAnimationInfo__uget_dx(this)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_setDy_1__pI(this int64, p_dy int64) int64 {
    var l_dy int64 = p_dy
    _ = l_dy
        ImageArrayRotationAnimationInfo__uset_dy(this, l_dy)
    return 0
    return 0
}
func ImageArrayRotationAnimationInfo__m_getDy_0(this int64) int64 {
        return ImageArrayRotationAnimationInfo__uget_dy(this)
    return 0
    return 0
}

