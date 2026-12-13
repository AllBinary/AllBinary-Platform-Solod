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
// jpackage org.allbinary.game.physics.velocity

// jclass DragVelocityBehavior extends VelocityBehaviorBase
var DragVelocityBehavior__sinit int64 = 0
var DragVelocityBehavior__sv_instance int64 = 0
func DragVelocityBehavior__sget_instance() int64 {
    DragVelocityBehavior__clinit()
    return DragVelocityBehavior__sv_instance
    return 0
}
func DragVelocityBehavior__sset_instance(v int64) int64 {
    DragVelocityBehavior__clinit()
    DragVelocityBehavior__sv_instance = v
    return v
    return 0
}
func DragVelocityBehavior__clinit() int64 {
    if (DragVelocityBehavior__sinit != 0) {
        return 0
    }
    DragVelocityBehavior__sinit = 1
    VelocityBehaviorBase__clinit()
    DragVelocityBehavior__sv_instance = DragVelocityBehavior__new_0()
    return 0
    return 0
}
func DragVelocityBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func DragVelocityBehavior__init_0(this int64) int64 {
    VelocityBehaviorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DragVelocityBehavior__initFields(this)
    return 0
}
func DragVelocityBehavior__new_0() int64 {
    DragVelocityBehavior__clinit()
    var this int64 = jnew(jcid_DragVelocityBehavior, jsize_DragVelocityBehavior)
    _ = this
    DragVelocityBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DragVelocityBehavior__m_reduce_3__pOII(this int64, p_velocityProperties int64, p_nominator int64, p_denominator int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_nominator int64 = p_nominator
    _ = l_nominator
    var l_denominator int64 = p_denominator
    _ = l_denominator
        if jt(jb(jm_getUnscaled_0(jm_getVelocityXBasicDecimalP_0(l_velocityProperties)) != 0)) {
            var l_basicDecimal int64 = jm_getVelocityXBasicDecimalP_0(l_velocityProperties)
            _ = l_basicDecimal
            if (jexc != 0) {
    return 0
    }
            jm_multiplyint_1__hI(l_basicDecimal, l_nominator)
            if (jexc != 0) {
    return 0
    }
            jm_divideint_1__hI(l_basicDecimal, l_denominator)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jm_getUnscaled_0(jm_getVelocityYBasicDecimalP_0(l_velocityProperties)) != 0)) {
            var l_basicDecimal int64 = jm_getVelocityYBasicDecimalP_0(l_velocityProperties)
            _ = l_basicDecimal
            if (jexc != 0) {
    return 0
    }
            jm_multiplyint_1__hI(l_basicDecimal, l_nominator)
            if (jexc != 0) {
    return 0
    }
            jm_divideint_1__hI(l_basicDecimal, l_denominator)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DragVelocityBehavior__m_reduceX_3__pOII(this int64, p_velocityProperties int64, p_nominator int64, p_denominator int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_nominator int64 = p_nominator
    _ = l_nominator
    var l_denominator int64 = p_denominator
    _ = l_denominator
        var l_basicDecimal int64 = jm_getVelocityXBasicDecimalP_0(l_velocityProperties)
        _ = l_basicDecimal
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getUnscaled_0(l_basicDecimal) != 0)) {
            jm_multiplyint_1__hI(l_basicDecimal, l_nominator)
            if (jexc != 0) {
    return 0
    }
            jm_divideint_1__hI(l_basicDecimal, l_denominator)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DragVelocityBehavior__m_reduceY_3__pOII(this int64, p_velocityProperties int64, p_nominator int64, p_denominator int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_nominator int64 = p_nominator
    _ = l_nominator
    var l_denominator int64 = p_denominator
    _ = l_denominator
        if jt(jb(jm_getUnscaled_0(jm_getVelocityYBasicDecimalP_0(l_velocityProperties)) != 0)) {
            var l_basicDecimal int64 = jm_getVelocityYBasicDecimalP_0(l_velocityProperties)
            _ = l_basicDecimal
            if (jexc != 0) {
    return 0
    }
            jm_multiplyint_1__hI(l_basicDecimal, l_nominator)
            if (jexc != 0) {
    return 0
    }
            jm_divideint_1__hI(l_basicDecimal, l_denominator)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

