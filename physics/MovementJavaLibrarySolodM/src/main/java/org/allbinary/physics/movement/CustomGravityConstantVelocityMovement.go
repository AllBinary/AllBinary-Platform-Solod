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

// jclass CustomGravityConstantVelocityMovement extends BasicConstantVelocityMovement
// jfield CustomGravityConstantVelocityMovement customGravity gravityUtil
var CustomGravityConstantVelocityMovement__sinit int64 = 0
func CustomGravityConstantVelocityMovement__clinit() int64 {
    if (CustomGravityConstantVelocityMovement__sinit != 0) {
        return 0
    }
    CustomGravityConstantVelocityMovement__sinit = 1
    BasicConstantVelocityMovement__clinit()
    return 0
    return 0
}
func CustomGravityConstantVelocityMovement__initFields(this int64) int64 {
    CustomGravityConstantVelocityMovement__uset_gravityUtil(this, GravityUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomGravityConstantVelocityMovement__init_2(this int64, p_speedBasicDecimal int64, p_customGravity int64) int64 {
    var l_speedBasicDecimal int64 = p_speedBasicDecimal
    _ = l_speedBasicDecimal
    var l_customGravity int64 = p_customGravity
    _ = l_customGravity
        BasicConstantVelocityMovement__init_2(this, l_speedBasicDecimal, VelocityProperties__new_2(ji(jm_getUnscaled_0(l_speedBasicDecimal)), ji(jm_getUnscaled_0(l_speedBasicDecimal))))
        if (jexc != 0) {
    return 0
    }
        CustomGravityConstantVelocityMovement__initFields(this)
        CustomGravityConstantVelocityMovement__uset_customGravity(this, l_customGravity)
    return 0
    return 0
}
func CustomGravityConstantVelocityMovement__new_2(p_speedBasicDecimal int64, p_customGravity int64) int64 {
    CustomGravityConstantVelocityMovement__clinit()
    var this int64 = jnew(jcid_CustomGravityConstantVelocityMovement, jsize_CustomGravityConstantVelocityMovement)
    _ = this
    CustomGravityConstantVelocityMovement__init_2(this, p_speedBasicDecimal, p_customGravity)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomGravityConstantVelocityMovement__m_process_1__pO(this int64, p_layer int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
        BasicConstantVelocityMovement__m_process_1__hO__xAllBinaryGameLayer(this, l_layer)
        if (jexc != 0) {
    return 0
    }
        jm_process_2__hUI(CustomGravityConstantVelocityMovement__uget_gravityUtil(this), jm_getVelocityProperties_0(this), CustomGravityConstantVelocityMovement__uget_customGravity(this))
        if (jexc != 0) {
    return 0
    }
        var l_velocityProperties int64 = jm_getVelocityProperties_0(this)
        _ = l_velocityProperties
        if (jexc != 0) {
    return 0
    }
        jm_limitMaxYForwardVelocity_0(l_velocityProperties)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

