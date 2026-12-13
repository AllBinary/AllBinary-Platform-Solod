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
// jpackage org.allbinary.animation

// jclass VectorRotationAnimation extends VectorBaseRotationAnimation
var VectorRotationAnimation__sinit int64 = 0
func VectorRotationAnimation__clinit() int64 {
    if (VectorRotationAnimation__sinit != 0) {
        return 0
    }
    VectorRotationAnimation__sinit = 1
    VectorBaseRotationAnimation__clinit()
    return 0
    return 0
}
func VectorRotationAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func VectorRotationAnimation__init_3(this int64, p_currentPoints int64, p_basicColor int64, p_animationBehavior int64) int64 {
    var l_currentPoints int64 = p_currentPoints
    _ = l_currentPoints
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        VectorBaseRotationAnimation__init_4(this, AngleInfo__s_getInstance_1__hI(jr_i16((jidiv(jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0()), jr_alen(l_currentPoints))))), l_currentPoints, l_basicColor, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        VectorRotationAnimation__initFields(this)
        jm_adjustAngle_1__hI(VectorRotationAnimation__uget_angleInfo(this), jm_getFrame_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationAnimation__new_3(p_currentPoints int64, p_basicColor int64, p_animationBehavior int64) int64 {
    VectorRotationAnimation__clinit()
    var this int64 = jnew(jcid_VectorRotationAnimation, jsize_VectorRotationAnimation)
    _ = this
    VectorRotationAnimation__init_3(this, p_currentPoints, p_basicColor, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorRotationAnimation__m_setFrameByDirection_1__pO(this int64, p_direction int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
        var l_angle int64 = jm_getFrameAngle_1__hO__xDirection(VectorRotationAnimation__uget_directionUtil(this), l_direction)
        _ = l_angle
        if (jexc != 0) {
    return 0
    }
        jm_adjustFrameToAngle_1__hO__xAngle(this, l_angle)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationAnimation__m_setFrameToAngle_1__pO(this int64, p_angle int64) int64 {
    var l_angle int64 = p_angle
    _ = l_angle
        jm_adjustFrameToAngle_1__hO__xAngle(this, l_angle)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationAnimation__m_setFrame_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        VectorBaseRotationAnimation__m_setFrame_1__hI(this, l_index)
        if (jexc != 0) {
    return 0
    }
        jm_adjustAngle_1__hI(VectorRotationAnimation__uget_angleInfo(this), jm_getFrame_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationAnimation__m_adjustFrame_1__pI(this int64, p_newAngle int64) int64 {
    var l_newAngle int64 = p_newAngle
    _ = l_newAngle
        jm_setFrame_1__hI(this, jm_getFrameForAngle_2__hII(VectorRotationAnimation__uget_frameUtil(this), l_newAngle, jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(VectorRotationAnimation__uget_angleInfo(this)))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VectorRotationAnimation__m_adjustFrameToAngle_1__pO(this int64, p_newAngle int64) int64 {
    var l_newAngle int64 = p_newAngle
    _ = l_newAngle
        jm_adjustFrame_1__hI(this, jm_getValue_0(l_newAngle))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

