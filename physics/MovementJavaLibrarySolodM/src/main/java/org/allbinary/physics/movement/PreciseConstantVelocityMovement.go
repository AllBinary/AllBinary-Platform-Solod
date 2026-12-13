// Generated Code Do Not Modify
// jpackage org.allbinary.physics.movement

// jclass PreciseConstantVelocityMovement extends BasicConstantVelocityMovement
// jfield PreciseConstantVelocityMovement accumulatedX accumulatedY accumulatedZ factorValue
var PreciseConstantVelocityMovement__sinit int64 = 0
func PreciseConstantVelocityMovement__clinit() int64 {
    if (PreciseConstantVelocityMovement__sinit != 0) {
        return 0
    }
    PreciseConstantVelocityMovement__sinit = 1
    BasicConstantVelocityMovement__clinit()
    return 0
    return 0
}
func PreciseConstantVelocityMovement__initFields(this int64) int64 {
    PreciseConstantVelocityMovement__uset_factorValue(this, jgetf_DEFAULT_SCALE_VALUE(ScaleFactorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PreciseConstantVelocityMovement__init_2(this int64, p_basicDecimal int64, p_velocityProperties int64) int64 {
    var l_basicDecimal int64 = p_basicDecimal
    _ = l_basicDecimal
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
        BasicConstantVelocityMovement__init_2(this, l_basicDecimal, l_velocityProperties)
        if (jexc != 0) {
    return 0
    }
        PreciseConstantVelocityMovement__initFields(this)
    return 0
    return 0
}
func PreciseConstantVelocityMovement__new_2(p_basicDecimal int64, p_velocityProperties int64) int64 {
    PreciseConstantVelocityMovement__clinit()
    var this int64 = jnew(jcid_PreciseConstantVelocityMovement, jsize_PreciseConstantVelocityMovement)
    _ = this
    PreciseConstantVelocityMovement__init_2(this, p_basicDecimal, p_velocityProperties)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PreciseConstantVelocityMovement__m_init_3__pOII(this int64, p_speedBasicDecimal int64, p_angle int64, p_otherAngle int64) int64 {
    var l_speedBasicDecimal int64 = p_speedBasicDecimal
    _ = l_speedBasicDecimal
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
    return 0
    return 0
}
func PreciseConstantVelocityMovement__m_process_1__pO(this int64, p_layer int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
        var l_mathUtil int64 = MathUtil__s_getInstance_0()
        _ = l_mathUtil
        if (jexc != 0) {
    return 0
    }
        var l_velocityProperties int64 = jm_getVelocityProperties_0(this)
        _ = l_velocityProperties
        if (jexc != 0) {
    return 0
    }
        PreciseConstantVelocityMovement__uset_accumulatedX(this, ji((jladd(PreciseConstantVelocityMovement__uget_accumulatedX(this), jm_getUnscaled_0(jm_getVelocityXBasicDecimalP_0(l_velocityProperties))))))
        if (jexc != 0) {
    return 0
    }
        PreciseConstantVelocityMovement__uset_accumulatedY(this, ji((jladd(PreciseConstantVelocityMovement__uget_accumulatedY(this), jm_getUnscaled_0(jm_getVelocityYBasicDecimalP_0(l_velocityProperties))))))
        if (jexc != 0) {
    return 0
    }
        PreciseConstantVelocityMovement__uset_accumulatedZ(this, ji((jladd(PreciseConstantVelocityMovement__uget_accumulatedZ(this), jm_getUnscaled_0(jm_getVelocityZBasicDecimalP_0(l_velocityProperties))))))
        if (jexc != 0) {
    return 0
    }
        jm_moveDXYZ_3__hIII(l_layer, jidiv(PreciseConstantVelocityMovement__uget_accumulatedX(this), PreciseConstantVelocityMovement__uget_factorValue(this)), jidiv(PreciseConstantVelocityMovement__uget_accumulatedY(this), PreciseConstantVelocityMovement__uget_factorValue(this)), jidiv(PreciseConstantVelocityMovement__uget_accumulatedZ(this), PreciseConstantVelocityMovement__uget_factorValue(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_abs_1__hI(l_mathUtil, PreciseConstantVelocityMovement__uget_accumulatedX(this)) > PreciseConstantVelocityMovement__uget_factorValue(this))) {
            PreciseConstantVelocityMovement__uset_accumulatedX(this, 0)
        }
        if jt(jb(jm_abs_1__hI(l_mathUtil, PreciseConstantVelocityMovement__uget_accumulatedY(this)) > PreciseConstantVelocityMovement__uget_factorValue(this))) {
            PreciseConstantVelocityMovement__uset_accumulatedY(this, 0)
        }
        if jt(jb(jm_abs_1__hI(l_mathUtil, PreciseConstantVelocityMovement__uget_accumulatedZ(this)) > PreciseConstantVelocityMovement__uget_factorValue(this))) {
            PreciseConstantVelocityMovement__uset_accumulatedZ(this, 0)
        }
    return 0
    return 0
}

