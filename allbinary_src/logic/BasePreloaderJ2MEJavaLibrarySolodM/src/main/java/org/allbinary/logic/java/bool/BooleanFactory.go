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
// jpackage org.allbinary.logic.java.bool

// jclass BooleanFactory extends Object
// jfield BooleanFactory TRUE FALSE TRUE_STRING FALSE_STRING YES NO
var BooleanFactory__sinit int64 = 0
var BooleanFactory__sv_instance int64 = 0
func BooleanFactory__sget_instance() int64 {
    BooleanFactory__clinit()
    return BooleanFactory__sv_instance
    return 0
}
func BooleanFactory__sset_instance(v int64) int64 {
    BooleanFactory__clinit()
    BooleanFactory__sv_instance = v
    return v
    return 0
}
func BooleanFactory__clinit() int64 {
    if (BooleanFactory__sinit != 0) {
        return 0
    }
    BooleanFactory__sinit = 1
    Object__clinit()
    BooleanFactory__sv_instance = BooleanFactory__new_0()
    return 0
    return 0
}
func BooleanFactory__initFields(this int64) int64 {
    BooleanFactory__uset_TRUE(this, Boolean__new_1(1))
    if (jexc != 0) {
        return 0
    }
    BooleanFactory__uset_FALSE(this, Boolean__new_1(0))
    if (jexc != 0) {
        return 0
    }
    BooleanFactory__uset_TRUE_STRING(this, jm_toString_0(BooleanFactory__uget_TRUE(this)))
    if (jexc != 0) {
        return 0
    }
    BooleanFactory__uset_FALSE_STRING(this, jm_toString_0(BooleanFactory__uget_FALSE(this)))
    if (jexc != 0) {
        return 0
    }
    BooleanFactory__uset_YES(this, jr_literal(&jls_5701577075ff, "yes"))
    if (jexc != 0) {
        return 0
    }
    BooleanFactory__uset_NO(this, jr_literal(&jls_bb9c3f3a9c41, "no"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BooleanFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BooleanFactory__initFields(this)
    return 0
}
func BooleanFactory__new_0() int64 {
    BooleanFactory__clinit()
    var this int64 = jnew(jcid_BooleanFactory, jsize_BooleanFactory)
    _ = this
    BooleanFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BooleanFactory__s_getInstance_0() int64 {
    BooleanFactory__clinit()
        return BooleanFactory__sget_instance()
    return 0
    return 0
}
func BooleanFactory__m_toStringb_1__pZ(this int64, p_bool int64) int64 {
    var l_bool int64 = p_bool
    _ = l_bool
        if jt(l_bool) {
            return BooleanFactory__uget_TRUE_STRING(this)
        } else {
            return BooleanFactory__uget_FALSE_STRING(this)
        }
    return 0
    return 0
}
var jls_5701577075ff int64 = 0
var jls_bb9c3f3a9c41 int64 = 0

