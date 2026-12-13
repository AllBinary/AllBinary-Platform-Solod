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
// jpackage org.allbinary.physics.movement

// jclass ConstantVelocityNotifyViewChangeMovement extends Movement
// jfield ConstantVelocityNotifyViewChangeMovement basicVelocityProperties speedBasicDecimal axisMathVectorUtil
var ConstantVelocityNotifyViewChangeMovement__sinit int64 = 0
func ConstantVelocityNotifyViewChangeMovement__clinit() int64 {
    if (ConstantVelocityNotifyViewChangeMovement__sinit != 0) {
        return 0
    }
    ConstantVelocityNotifyViewChangeMovement__sinit = 1
    Movement__clinit()
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__initFields(this int64) int64 {
    ConstantVelocityNotifyViewChangeMovement__uset_axisMathVectorUtil(this, AxisMathVectorUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__init_0(this int64) int64 {
    Movement__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ConstantVelocityNotifyViewChangeMovement__initFields(this)
        ConstantVelocityNotifyViewChangeMovement__uset_speedBasicDecimal(this, BasicDecimal__sget_ZERO_BIGDECIMAL())
        ConstantVelocityNotifyViewChangeMovement__uset_basicVelocityProperties(this, BasicVelocityProperties__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__new_0() int64 {
    ConstantVelocityNotifyViewChangeMovement__clinit()
    var this int64 = jnew(jcid_ConstantVelocityNotifyViewChangeMovement, jsize_ConstantVelocityNotifyViewChangeMovement)
    _ = this
    ConstantVelocityNotifyViewChangeMovement__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__m_init_3__pOII(this int64, p_speedBasicDecimal int64, p_angle int64, p_otherAngle int64) int64 {
    var l_speedBasicDecimal int64 = p_speedBasicDecimal
    _ = l_speedBasicDecimal
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
        ConstantVelocityNotifyViewChangeMovement__uset_speedBasicDecimal(this, l_speedBasicDecimal)
        var l_angleFactory int64 = AngleFactory__s_getInstance_0()
        _ = l_angleFactory
        if (jexc != 0) {
    return 0
    }
        jm_setVelocityWithBigDecimal_3__hOUU(ConstantVelocityNotifyViewChangeMovement__uget_basicVelocityProperties(this), l_speedBasicDecimal, jm_getAt_1__hI(l_angleFactory, l_angle), jm_getAt_1__hI(l_angleFactory, l_otherAngle))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__m_moveOutsideRadius_4__pOLII(this int64, p_layer int64, p_radius int64, p_angle int64, p_otherAngle int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_radius int64 = p_radius
    _ = l_radius
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
        var l_scaleFactorValue int64 = jm_getScaledFactorValue_0(ConstantVelocityNotifyViewChangeMovement__uget_speedBasicDecimal(this))
        _ = l_scaleFactorValue
        if (jexc != 0) {
    return 0
    }
        var l_xVector int64 = ji((jldiv(jm_calculateX_2__hLI(ConstantVelocityNotifyViewChangeMovement__uget_axisMathVectorUtil(this), l_radius, l_angle), l_scaleFactorValue)))
        _ = l_xVector
        if (jexc != 0) {
    return 0
    }
        var l_yVector int64 = ji((jldiv(jm_calculateY_2__hLI(ConstantVelocityNotifyViewChangeMovement__uget_axisMathVectorUtil(this), l_radius, l_angle), l_scaleFactorValue)))
        _ = l_yVector
        if (jexc != 0) {
    return 0
    }
        var l_zVector int64 = ji((jldiv(jm_calculateZ_2__hLI(ConstantVelocityNotifyViewChangeMovement__uget_axisMathVectorUtil(this), l_radius, l_otherAngle), l_scaleFactorValue)))
        _ = l_zVector
        if (jexc != 0) {
    return 0
    }
        jm_moveDXYZ_3__hIII(l_layer, l_xVector, l_yVector, l_zVector)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__m_process_1__pO(this int64, p_layer int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
        var l_x int64 = jm_getScaled_0(jm_getVelocityXBasicDecimalP_0(ConstantVelocityNotifyViewChangeMovement__uget_basicVelocityProperties(this)))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getScaled_0(jm_getVelocityYBasicDecimalP_0(ConstantVelocityNotifyViewChangeMovement__uget_basicVelocityProperties(this)))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_z int64 = jm_getScaled_0(jm_getVelocityZBasicDecimalP_0(ConstantVelocityNotifyViewChangeMovement__uget_basicVelocityProperties(this)))
        _ = l_z
        if (jexc != 0) {
    return 0
    }
        jm_moveDXYZ_3__hIII(l_layer, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jb(l_x != 0)) || jt(jb(l_y != 0)))) || jt(jb(l_z != 0)))) {
            jm_onViewPositionChangeEvent_0(l_layer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ConstantVelocityNotifyViewChangeMovement__m_stop_0(this int64) int64 {
        jm_zero_0(ConstantVelocityNotifyViewChangeMovement__uget_basicVelocityProperties(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

