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

// jclass BasicConstantVelocityMovement extends Movement implements VelocityInterfaceCompositeInterface
// jfield BasicConstantVelocityMovement velocityProperties speedBasicDecimal axisMathVectorUtil
var BasicConstantVelocityMovement__sinit int64 = 0
func BasicConstantVelocityMovement__clinit() int64 {
    if (BasicConstantVelocityMovement__sinit != 0) {
        return 0
    }
    BasicConstantVelocityMovement__sinit = 1
    Movement__clinit()
    return 0
    return 0
}
func BasicConstantVelocityMovement__initFields(this int64) int64 {
    BasicConstantVelocityMovement__uset_speedBasicDecimal(this, BasicDecimal__sget_ZERO_BIGDECIMAL())
    if (jexc != 0) {
        return 0
    }
    BasicConstantVelocityMovement__uset_axisMathVectorUtil(this, AxisMathVectorUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicConstantVelocityMovement__init_2(this int64, p_basicDecimal int64, p_velocityProperties int64) int64 {
    var l_basicDecimal int64 = p_basicDecimal
    _ = l_basicDecimal
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    Movement__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicConstantVelocityMovement__initFields(this)
        jm_setSpeedBasicDecimal_1__hO__xBasicDecimal(this, l_basicDecimal)
        if (jexc != 0) {
    return 0
    }
        BasicConstantVelocityMovement__uset_velocityProperties(this, l_velocityProperties)
    return 0
    return 0
}
func BasicConstantVelocityMovement__new_2(p_basicDecimal int64, p_velocityProperties int64) int64 {
    BasicConstantVelocityMovement__clinit()
    var this int64 = jnew(jcid_BasicConstantVelocityMovement, jsize_BasicConstantVelocityMovement)
    _ = this
    BasicConstantVelocityMovement__init_2(this, p_basicDecimal, p_velocityProperties)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicConstantVelocityMovement__m_init_3__pOII(this int64, p_speedBasicDecimal int64, p_angle int64, p_otherAngle int64) int64 {
    var l_speedBasicDecimal int64 = p_speedBasicDecimal
    _ = l_speedBasicDecimal
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
        BasicConstantVelocityMovement__uset_speedBasicDecimal(this, l_speedBasicDecimal)
        var l_angleFactory int64 = AngleFactory__s_getInstance_0()
        _ = l_angleFactory
        if (jexc != 0) {
    return 0
    }
        jm_setVelocityWithBigDecimal_3__hOUU(BasicConstantVelocityMovement__uget_velocityProperties(this), l_speedBasicDecimal, jm_getAt_1__hI(l_angleFactory, l_angle), jm_getAt_1__hI(l_angleFactory, l_otherAngle))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_moveOutsideRadius_4__pOLII(this int64, p_layer int64, p_radius int64, p_angle int64, p_otherAngle int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_radius int64 = p_radius
    _ = l_radius
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
        var l_scaleFactorValue int64 = jm_getScaledFactorValue_0(BasicConstantVelocityMovement__uget_speedBasicDecimal(this))
        _ = l_scaleFactorValue
        if (jexc != 0) {
    return 0
    }
        var l_xVector int64 = ji((jldiv(jm_calculateX_2__hLI(BasicConstantVelocityMovement__uget_axisMathVectorUtil(this), l_radius, l_angle), l_scaleFactorValue)))
        _ = l_xVector
        if (jexc != 0) {
    return 0
    }
        var l_yVector int64 = ji((jldiv(jm_calculateY_2__hLI(BasicConstantVelocityMovement__uget_axisMathVectorUtil(this), l_radius, l_angle), l_scaleFactorValue)))
        _ = l_yVector
        if (jexc != 0) {
    return 0
    }
        var l_zVector int64 = ji((jldiv(jm_calculateZ_2__hLI(BasicConstantVelocityMovement__uget_axisMathVectorUtil(this), l_radius, l_otherAngle), l_scaleFactorValue)))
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
func BasicConstantVelocityMovement__m_process_1__pO(this int64, p_layer int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
        jm_moveDXYZ_3__hIII(l_layer, jm_getScaled_0(jm_getVelocityXBasicDecimalP_0(BasicConstantVelocityMovement__uget_velocityProperties(this))), jm_getScaled_0(jm_getVelocityYBasicDecimalP_0(BasicConstantVelocityMovement__uget_velocityProperties(this))), jm_getScaled_0(jm_getVelocityZBasicDecimalP_0(BasicConstantVelocityMovement__uget_velocityProperties(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_toString_0(this int64) int64 {
        return jm_toString_0(BasicConstantVelocityMovement__uget_velocityProperties(this))
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_stop_0(this int64) int64 {
        jm_zero_0(BasicConstantVelocityMovement__uget_velocityProperties(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_getVelocityProperties_0(this int64) int64 {
        return BasicConstantVelocityMovement__uget_velocityProperties(this)
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_setVelocityProperties_1__pO(this int64, p_velocityProperties int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
        BasicConstantVelocityMovement__uset_velocityProperties(this, l_velocityProperties)
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_setSpeedBasicDecimal_1__pO(this int64, p_speedBasicDecimal int64) int64 {
    var l_speedBasicDecimal int64 = p_speedBasicDecimal
    _ = l_speedBasicDecimal
        BasicConstantVelocityMovement__uset_speedBasicDecimal(this, l_speedBasicDecimal)
    return 0
    return 0
}
func BasicConstantVelocityMovement__m_getSpeedBasicDecimal_0(this int64) int64 {
        return BasicConstantVelocityMovement__uget_speedBasicDecimal(this)
    return 0
    return 0
}

