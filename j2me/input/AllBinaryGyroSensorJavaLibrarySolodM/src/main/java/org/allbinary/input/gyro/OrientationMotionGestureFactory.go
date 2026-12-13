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
// jpackage org.allbinary.input.gyro

// jclass OrientationMotionGestureFactory extends Object
// jfield OrientationMotionGestureFactory LEFT RIGHT UP DOWN ROLL_LEFT ROLL_RIGHT
var OrientationMotionGestureFactory__sinit int64 = 0
var OrientationMotionGestureFactory__sv_instance int64 = 0
func OrientationMotionGestureFactory__sget_instance() int64 {
    OrientationMotionGestureFactory__clinit()
    return OrientationMotionGestureFactory__sv_instance
    return 0
}
func OrientationMotionGestureFactory__sset_instance(v int64) int64 {
    OrientationMotionGestureFactory__clinit()
    OrientationMotionGestureFactory__sv_instance = v
    return v
    return 0
}
func OrientationMotionGestureFactory__clinit() int64 {
    if (OrientationMotionGestureFactory__sinit != 0) {
        return 0
    }
    OrientationMotionGestureFactory__sinit = 1
    Object__clinit()
    OrientationMotionGestureFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func OrientationMotionGestureFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func OrientationMotionGestureFactory__s_getInstance_0() int64 {
    OrientationMotionGestureFactory__clinit()
        if jt(jb(OrientationMotionGestureFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            OrientationMotionGestureFactory__sset_instance(OrientationMotionGestureFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return OrientationMotionGestureFactory__sget_instance()
    return 0
    return 0
}
func OrientationMotionGestureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OrientationMotionGestureFactory__initFields(this)
        var l_MAX int64 = jgetf_MAX(InputFactory__s_getInstance_0())
        _ = l_MAX
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 20), jr_literal(&jls_c135f8bb8784, "Left Orient")))
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 21), jr_literal(&jls_02ebe28c79e2, "Right Orient")))
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_UP(this, MotionGestureInput__new_2(ji(l_MAX - 22), jr_literal(&jls_2faee06b3792, "Up Orient")))
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_DOWN(this, MotionGestureInput__new_2(ji(l_MAX - 23), jr_literal(&jls_e9e1e2b74c1c, "Down Orient")))
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_ROLL_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 24), jr_literal(&jls_cdceb51458e1, "Roll Left")))
        if (jexc != 0) {
    return 0
    }
        OrientationMotionGestureFactory__uset_ROLL_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 25), jr_literal(&jls_a13292f85da5, "Roll Right")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OrientationMotionGestureFactory__new_0() int64 {
    OrientationMotionGestureFactory__clinit()
    var this int64 = jnew(jcid_OrientationMotionGestureFactory, jsize_OrientationMotionGestureFactory)
    _ = this
    OrientationMotionGestureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_c135f8bb8784 int64 = 0
var jls_02ebe28c79e2 int64 = 0
var jls_2faee06b3792 int64 = 0
var jls_e9e1e2b74c1c int64 = 0
var jls_cdceb51458e1 int64 = 0
var jls_a13292f85da5 int64 = 0

