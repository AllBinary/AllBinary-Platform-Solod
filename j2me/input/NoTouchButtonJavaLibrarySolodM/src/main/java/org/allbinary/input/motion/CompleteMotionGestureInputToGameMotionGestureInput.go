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
// jpackage org.allbinary.input.motion

// jclass CompleteMotionGestureInputToGameMotionGestureInput extends Object
// jfield CompleteMotionGestureInputToGameMotionGestureInput commonStrings
var CompleteMotionGestureInputToGameMotionGestureInput__sinit int64 = 0
var CompleteMotionGestureInputToGameMotionGestureInput__sv_instance int64 = 0
func CompleteMotionGestureInputToGameMotionGestureInput__sget_instance() int64 {
    CompleteMotionGestureInputToGameMotionGestureInput__clinit()
    return CompleteMotionGestureInputToGameMotionGestureInput__sv_instance
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__sset_instance(v int64) int64 {
    CompleteMotionGestureInputToGameMotionGestureInput__clinit()
    CompleteMotionGestureInputToGameMotionGestureInput__sv_instance = v
    return v
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__clinit() int64 {
    if (CompleteMotionGestureInputToGameMotionGestureInput__sinit != 0) {
        return 0
    }
    CompleteMotionGestureInputToGameMotionGestureInput__sinit = 1
    Object__clinit()
    CompleteMotionGestureInputToGameMotionGestureInput__sv_instance = CompleteMotionGestureInputToGameMotionGestureInput__new_0()
    return 0
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__initFields(this int64) int64 {
    CompleteMotionGestureInputToGameMotionGestureInput__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CompleteMotionGestureInputToGameMotionGestureInput__initFields(this)
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__new_0() int64 {
    CompleteMotionGestureInputToGameMotionGestureInput__clinit()
    var this int64 = jnew(jcid_CompleteMotionGestureInputToGameMotionGestureInput, jsize_CompleteMotionGestureInputToGameMotionGestureInput)
    _ = this
    CompleteMotionGestureInputToGameMotionGestureInput__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__s_getInstance_0() int64 {
    CompleteMotionGestureInputToGameMotionGestureInput__clinit()
        return CompleteMotionGestureInputToGameMotionGestureInput__sget_instance()
    return 0
    return 0
}
func CompleteMotionGestureInputToGameMotionGestureInput__m_init_0(this int64) int64 {
        PreLogUtil__s_put_3__hSOS(jr_literal(&jls_374cff4d9354, "No Touch Button = No Compound Motion Gestures"), this, jgetf_INIT(CompleteMotionGestureInputToGameMotionGestureInput__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_374cff4d9354 int64 = 0

