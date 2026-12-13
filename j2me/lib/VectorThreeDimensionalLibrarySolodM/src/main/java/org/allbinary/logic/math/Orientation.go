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
// jpackage org.allbinary.logic.math

// jclass Orientation extends Object
// jfield Orientation yaw pitch roll
var Orientation__sinit int64 = 0
var Orientation__sv_NONE int64 = 0
func Orientation__sget_NONE() int64 {
    Orientation__clinit()
    return Orientation__sv_NONE
    return 0
}
func Orientation__sset_NONE(v int64) int64 {
    Orientation__clinit()
    Orientation__sv_NONE = v
    return v
    return 0
}
var Orientation__sv_SINGLETON int64 = 0
func Orientation__sget_SINGLETON() int64 {
    Orientation__clinit()
    return Orientation__sv_SINGLETON
    return 0
}
func Orientation__sset_SINGLETON(v int64) int64 {
    Orientation__clinit()
    Orientation__sv_SINGLETON = v
    return v
    return 0
}
func Orientation__clinit() int64 {
    if (Orientation__sinit != 0) {
        return 0
    }
    Orientation__sinit = 1
    Object__clinit()
    Orientation__sv_NONE = Orientation__new_3(0, 0, 0)
    Orientation__sv_SINGLETON = Orientation__new_3(0, 0, 0)
    return 0
    return 0
}
func Orientation__initFields(this int64) int64 {
    Orientation__uset_yaw(this, BasicDecimal__new_1(0))
    if (jexc != 0) {
        return 0
    }
    Orientation__uset_pitch(this, BasicDecimal__new_1(0))
    if (jexc != 0) {
        return 0
    }
    Orientation__uset_roll(this, BasicDecimal__new_1(0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Orientation__s_getInstance_3__pIII(p_yaw int64, p_pitch int64, p_roll int64) int64 {
    Orientation__clinit()
    var l_yaw int64 = p_yaw
    _ = l_yaw
    var l_pitch int64 = p_pitch
    _ = l_pitch
    var l_roll int64 = p_roll
    _ = l_roll
        jm_setint_1__hI(jgetf_yaw(Orientation__sget_SINGLETON()), l_yaw)
        if (jexc != 0) {
    return 0
    }
        jm_setint_1__hI(jgetf_pitch(Orientation__sget_SINGLETON()), l_pitch)
        if (jexc != 0) {
    return 0
    }
        jm_setint_1__hI(jgetf_roll(Orientation__sget_SINGLETON()), l_roll)
        if (jexc != 0) {
    return 0
    }
        return Orientation__sget_SINGLETON()
    return 0
    return 0
}
func Orientation__init_3(this int64, p_yaw int64, p_pitch int64, p_roll int64) int64 {
    var l_yaw int64 = p_yaw
    _ = l_yaw
    var l_pitch int64 = p_pitch
    _ = l_pitch
    var l_roll int64 = p_roll
    _ = l_roll
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Orientation__initFields(this)
        jm_setint_1__hI(Orientation__uget_yaw(this), l_yaw)
        if (jexc != 0) {
    return 0
    }
        jm_setint_1__hI(Orientation__uget_pitch(this), l_pitch)
        if (jexc != 0) {
    return 0
    }
        jm_setint_1__hI(Orientation__uget_roll(this), l_roll)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Orientation__new_3(p_yaw int64, p_pitch int64, p_roll int64) int64 {
    Orientation__clinit()
    var this int64 = jnew(jcid_Orientation, jsize_Orientation)
    _ = this
    Orientation__init_3(this, p_yaw, p_pitch, p_roll)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Orientation__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a90201b37645, "Y: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(Orientation__uget_yaw(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a77430fa00a7, " P: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(Orientation__uget_pitch(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8ed5526279e8, " R: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(Orientation__uget_roll(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_a90201b37645 int64 = 0
var jls_a77430fa00a7 int64 = 0
var jls_8ed5526279e8 int64 = 0

