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
// jpackage org.allbinary.logic.io

// jclass AbIOSystem extends Object
// jfield AbIOSystem type
var AbIOSystem__sinit int64 = 0
var AbIOSystem__sv_instance int64 = 0
func AbIOSystem__sget_instance() int64 {
    AbIOSystem__clinit()
    return AbIOSystem__sv_instance
    return 0
}
func AbIOSystem__sset_instance(v int64) int64 {
    AbIOSystem__clinit()
    AbIOSystem__sv_instance = v
    return v
    return 0
}
func AbIOSystem__clinit() int64 {
    if (AbIOSystem__sinit != 0) {
        return 0
    }
    AbIOSystem__sinit = 1
    Object__clinit()
    AbIOSystem__sv_instance = AbIOSystem__new_0()
    return 0
    return 0
}
func AbIOSystem__initFields(this int64) int64 {
    AbIOSystem__uset_type(this, jr_literal(&jls_deed6fe28a13, "java.io"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbIOSystem__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AbIOSystem__initFields(this)
    return 0
}
func AbIOSystem__new_0() int64 {
    AbIOSystem__clinit()
    var this int64 = jnew(jcid_AbIOSystem, jsize_AbIOSystem)
    _ = this
    AbIOSystem__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbIOSystem__s_getInstance_0() int64 {
    AbIOSystem__clinit()
        return AbIOSystem__sget_instance()
    return 0
    return 0
}
func AbIOSystem__m_getType_0(this int64) int64 {
        return AbIOSystem__uget_type(this)
    return 0
    return 0
}
func AbIOSystem__m_isType_1__pS(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        if jt(jb(jm_compareTo_1__hS(AbIOSystem__uget_type(this), l_type) == 0)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
var jls_deed6fe28a13 int64 = 0

