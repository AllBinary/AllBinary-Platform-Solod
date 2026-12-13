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

// jclass TrackballMotionGestureFactory extends Object
// jfield TrackballMotionGestureFactory LEFT RIGHT UP DOWN
var TrackballMotionGestureFactory__sinit int64 = 0
var TrackballMotionGestureFactory__sv_instance int64 = 0
func TrackballMotionGestureFactory__sget_instance() int64 {
    TrackballMotionGestureFactory__clinit()
    return TrackballMotionGestureFactory__sv_instance
    return 0
}
func TrackballMotionGestureFactory__sset_instance(v int64) int64 {
    TrackballMotionGestureFactory__clinit()
    TrackballMotionGestureFactory__sv_instance = v
    return v
    return 0
}
func TrackballMotionGestureFactory__clinit() int64 {
    if (TrackballMotionGestureFactory__sinit != 0) {
        return 0
    }
    TrackballMotionGestureFactory__sinit = 1
    Object__clinit()
    TrackballMotionGestureFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func TrackballMotionGestureFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func TrackballMotionGestureFactory__s_getInstance_0() int64 {
    TrackballMotionGestureFactory__clinit()
        if jt(jb(TrackballMotionGestureFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            TrackballMotionGestureFactory__sset_instance(TrackballMotionGestureFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return TrackballMotionGestureFactory__sget_instance()
    return 0
    return 0
}
func TrackballMotionGestureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TrackballMotionGestureFactory__initFields(this)
        var l_MAX int64 = jgetf_MAX(InputFactory__s_getInstance_0())
        _ = l_MAX
        if (jexc != 0) {
    return 0
    }
        TrackballMotionGestureFactory__uset_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 26), jr_literal(&jls_1a46b223db47, "L Trackball")))
        if (jexc != 0) {
    return 0
    }
        TrackballMotionGestureFactory__uset_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 27), jr_literal(&jls_b1a96146b5c0, "R Trackball")))
        if (jexc != 0) {
    return 0
    }
        TrackballMotionGestureFactory__uset_UP(this, MotionGestureInput__new_2(ji(l_MAX - 28), jr_literal(&jls_c2e1bcbef433, "Up Trackball")))
        if (jexc != 0) {
    return 0
    }
        TrackballMotionGestureFactory__uset_DOWN(this, MotionGestureInput__new_2(ji(l_MAX - 29), jr_literal(&jls_779f4470069c, "D Trackball")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TrackballMotionGestureFactory__new_0() int64 {
    TrackballMotionGestureFactory__clinit()
    var this int64 = jnew(jcid_TrackballMotionGestureFactory, jsize_TrackballMotionGestureFactory)
    _ = this
    TrackballMotionGestureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_1a46b223db47 int64 = 0
var jls_b1a96146b5c0 int64 = 0
var jls_c2e1bcbef433 int64 = 0
var jls_779f4470069c int64 = 0

