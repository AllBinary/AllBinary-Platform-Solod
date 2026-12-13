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
// jpackage org.allbinary.input.motion.gesture

// jclass MirrorMotionGestureEventUtil extends Object
// jfield MirrorMotionGestureEventUtil motionEventCircularPool
var MirrorMotionGestureEventUtil__sinit int64 = 0
var MirrorMotionGestureEventUtil__sv_instance int64 = 0
func MirrorMotionGestureEventUtil__sget_instance() int64 {
    MirrorMotionGestureEventUtil__clinit()
    return MirrorMotionGestureEventUtil__sv_instance
    return 0
}
func MirrorMotionGestureEventUtil__sset_instance(v int64) int64 {
    MirrorMotionGestureEventUtil__clinit()
    MirrorMotionGestureEventUtil__sv_instance = v
    return v
    return 0
}
func MirrorMotionGestureEventUtil__clinit() int64 {
    if (MirrorMotionGestureEventUtil__sinit != 0) {
        return 0
    }
    MirrorMotionGestureEventUtil__sinit = 1
    Object__clinit()
    MirrorMotionGestureEventUtil__sv_instance = MirrorMotionGestureEventUtil__new_0()
    return 0
    return 0
}
func MirrorMotionGestureEventUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func MirrorMotionGestureEventUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MirrorMotionGestureEventUtil__initFields(this)
        MirrorMotionGestureEventUtil__uset_motionEventCircularPool(this, MotionEventCircularPool__s_createPool_1__hI(Integer__sget_MAX_VALUE()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MirrorMotionGestureEventUtil__new_0() int64 {
    MirrorMotionGestureEventUtil__clinit()
    var this int64 = jnew(jcid_MirrorMotionGestureEventUtil, jsize_MirrorMotionGestureEventUtil)
    _ = this
    MirrorMotionGestureEventUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MirrorMotionGestureEventUtil__m_mirrorVerticle_2__pOI(this int64, p_motionGestureEvent int64, p_halfWidth int64) int64 {
    var l_motionGestureEvent int64 = p_motionGestureEvent
    _ = l_motionGestureEvent
    var l_halfWidth int64 = p_halfWidth
    _ = l_halfWidth
        var l_event int64 = jm_getInstance_1__hU(MirrorMotionGestureEventUtil__uget_motionEventCircularPool(this), jm_getMotionGesture_0(l_motionGestureEvent))
        _ = l_event
        if (jexc != 0) {
    return 0
    }
        var l_previousNewX int64 = jm_getNewX_2__hII(this, jm_getX_0(jm_getPreviousPoint_0(l_motionGestureEvent)), l_halfWidth)
        _ = l_previousNewX
        if (jexc != 0) {
    return 0
    }
        var l_currentNewX int64 = jm_getNewX_2__hII(this, jm_getX_0(jm_getCurrentPoint_0(l_motionGestureEvent)), l_halfWidth)
        _ = l_currentNewX
        if (jexc != 0) {
    return 0
    }
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_mirroredPreviousPoint int64 = jm_createXY_2__hII(l_pointFactory, l_previousNewX, jm_getY_0(jm_getPreviousPoint_0(l_motionGestureEvent)))
        _ = l_mirroredPreviousPoint
        if (jexc != 0) {
    return 0
    }
        var l_mirroredCurrentPoint int64 = jm_createXY_2__hII(l_pointFactory, l_currentNewX, jm_getY_0(jm_getCurrentPoint_0(l_motionGestureEvent)))
        _ = l_mirroredCurrentPoint
        if (jexc != 0) {
    return 0
    }
        jm_setPreviousPoint_1__hO__xGPoint(l_event, l_mirroredPreviousPoint)
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentPoint_1__hO__xGPoint(l_event, l_mirroredCurrentPoint)
        if (jexc != 0) {
    return 0
    }
        return l_event
    return 0
    return 0
}
func MirrorMotionGestureEventUtil__m_getNewX_2__pII(this int64, p_x int64, p_halfWidth int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_halfWidth int64 = p_halfWidth
    _ = l_halfWidth
        var l_newX int64 = 0
        _ = l_newX
        if jt(jb(l_x > l_halfWidth)) {
            l_newX = ji(l_halfWidth - (ji(l_x - l_halfWidth)))
        } else {
            l_newX = ji(l_halfWidth + (ji(l_halfWidth - l_x)))
        }
        return l_newX
    return 0
    return 0
}
func MirrorMotionGestureEventUtil__s_getInstance_0() int64 {
    MirrorMotionGestureEventUtil__clinit()
        return MirrorMotionGestureEventUtil__sget_instance()
    return 0
    return 0
}

