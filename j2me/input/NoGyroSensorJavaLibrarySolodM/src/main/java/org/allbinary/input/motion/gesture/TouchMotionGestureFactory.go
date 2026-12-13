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

// jclass TouchMotionGestureFactory extends Object
// jfield TouchMotionGestureFactory LEFT RIGHT UP DOWN PRESSED RELEASED DIAGONAL_DOWN_RIGHT DIAGONAL_DOWN_LEFT DIAGONAL_UP_RIGHT DIAGONAL_UP_LEFT SCROLL_UP SCROLL_DOWN NO_MOTION LAST_MOTION
var TouchMotionGestureFactory__sinit int64 = 0
var TouchMotionGestureFactory__sv_instance int64 = 0
func TouchMotionGestureFactory__sget_instance() int64 {
    TouchMotionGestureFactory__clinit()
    return TouchMotionGestureFactory__sv_instance
    return 0
}
func TouchMotionGestureFactory__sset_instance(v int64) int64 {
    TouchMotionGestureFactory__clinit()
    TouchMotionGestureFactory__sv_instance = v
    return v
    return 0
}
func TouchMotionGestureFactory__clinit() int64 {
    if (TouchMotionGestureFactory__sinit != 0) {
        return 0
    }
    TouchMotionGestureFactory__sinit = 1
    Object__clinit()
    TouchMotionGestureFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func TouchMotionGestureFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchMotionGestureFactory__s_getInstance_0() int64 {
    TouchMotionGestureFactory__clinit()
        if jt(jb(TouchMotionGestureFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            TouchMotionGestureFactory__sset_instance(TouchMotionGestureFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return TouchMotionGestureFactory__sget_instance()
    return 0
    return 0
}
func TouchMotionGestureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchMotionGestureFactory__initFields(this)
        var l_MAX int64 = jgetf_MAX(InputFactory__s_getInstance_0())
        _ = l_MAX
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 3), jr_literal(&jls_8c21c0b8064f, "Left Touch")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 4), jr_literal(&jls_6b883d3e1d7f, "Right Touch")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_UP(this, MotionGestureInput__new_2(ji(l_MAX - 5), jr_literal(&jls_00f743952ebb, "Up Touch")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_DOWN(this, MotionGestureInput__new_2(ji(l_MAX - 6), jr_literal(&jls_fca72a82a055, "Down Touch")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_PRESSED(this, MotionGestureInput__new_2(ji(l_MAX - 7), jr_literal(&jls_fb823671081a, "Screen Press")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_RELEASED(this, MotionGestureInput__new_2(ji(l_MAX - 8), jr_literal(&jls_fdecbdb69a90, "Released")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_DIAGONAL_DOWN_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 9), jr_literal(&jls_b1333e2bacd9, "Diagonal Dn R")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_DIAGONAL_DOWN_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 10), jr_literal(&jls_59bde1486ea5, "Diagonal Dn L")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_DIAGONAL_UP_RIGHT(this, MotionGestureInput__new_2(ji(l_MAX - 11), jr_literal(&jls_861ab4d32856, "Diagonal Up R")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_DIAGONAL_UP_LEFT(this, MotionGestureInput__new_2(ji(l_MAX - 12), jr_literal(&jls_ffea08b96bce, "Diagonal Up L")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_SCROLL_UP(this, MotionGestureInput__new_2(ji(l_MAX - 13), jr_literal(&jls_cb749d98f0df, "Scroll Up")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_SCROLL_DOWN(this, MotionGestureInput__new_2(ji(l_MAX - 14), jr_literal(&jls_207af57eec32, "Scroll Down")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_NO_MOTION(this, MotionGestureInput__new_2(ji(l_MAX - 2), jr_literal(&jls_07189fdaf64e, "No Motion")))
        if (jexc != 0) {
    return 0
    }
        TouchMotionGestureFactory__uset_LAST_MOTION(this, MotionGestureInput__new_2(ji(l_MAX - 19), jr_literal(&jls_4bb1eea766f2, "Last Motion")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchMotionGestureFactory__new_0() int64 {
    TouchMotionGestureFactory__clinit()
    var this int64 = jnew(jcid_TouchMotionGestureFactory, jsize_TouchMotionGestureFactory)
    _ = this
    TouchMotionGestureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_8c21c0b8064f int64 = 0
var jls_6b883d3e1d7f int64 = 0
var jls_00f743952ebb int64 = 0
var jls_fca72a82a055 int64 = 0
var jls_fb823671081a int64 = 0
var jls_fdecbdb69a90 int64 = 0
var jls_b1333e2bacd9 int64 = 0
var jls_59bde1486ea5 int64 = 0
var jls_861ab4d32856 int64 = 0
var jls_ffea08b96bce int64 = 0
var jls_cb749d98f0df int64 = 0
var jls_207af57eec32 int64 = 0
var jls_07189fdaf64e int64 = 0
var jls_4bb1eea766f2 int64 = 0

