// Generated Code Do Not Modify
// jpackage org.allbinary.animation

// jclass NullRotationAnimation extends RotationAnimation
var NullRotationAnimation__sinit int64 = 0
func NullRotationAnimation__clinit() int64 {
    if (NullRotationAnimation__sinit != 0) {
        return 0
    }
    NullRotationAnimation__sinit = 1
    RotationAnimation__clinit()
    return 0
    return 0
}
func NullRotationAnimation__initFields(this int64) int64 {
    return 0
    return 0
}
func NullRotationAnimation__s_createTotalAngle_3__pOIO(p_angleInfo int64, p_totalAngle int64, p_animationBehavior int64) int64 {
    NullRotationAnimation__clinit()
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        return NullRotationAnimation__new_3(l_angleInfo, CircularIndexUtil__s_createInstance_1__hI(jidiv(l_totalAngle, jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(l_angleInfo)))), l_animationBehavior)
    return 0
    return 0
}
func NullRotationAnimation__s_createQuarter_1__pO(p_animationBehavior int64) int64 {
    NullRotationAnimation__clinit()
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        return NullRotationAnimation__new_3(AngleInfo__s_getInstance_1__hI(jgetf_QUARTER_TOTAL_ANGLE(AngleFactory__s_getInstance_0())), CircularIndexUtil__s_createInstance_1__hI(4), l_animationBehavior)
    return 0
    return 0
}
func NullRotationAnimation__init_3(this int64, p_angleInfo int64, p_circularIndexUtil int64, p_animationBehavior int64) int64 {
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_circularIndexUtil int64 = p_circularIndexUtil
    _ = l_circularIndexUtil
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        RotationAnimation__init_3(this, l_angleInfo, l_circularIndexUtil, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        NullRotationAnimation__initFields(this)
    return 0
    return 0
}
func NullRotationAnimation__new_3(p_angleInfo int64, p_circularIndexUtil int64, p_animationBehavior int64) int64 {
    NullRotationAnimation__clinit()
    var this int64 = jnew(jcid_NullRotationAnimation, jsize_NullRotationAnimation)
    _ = this
    NullRotationAnimation__init_3(this, p_angleInfo, p_circularIndexUtil, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullRotationAnimation__m_getAnimationSize_0(this int64) int64 {
        return 0
    return 0
    return 0
}

