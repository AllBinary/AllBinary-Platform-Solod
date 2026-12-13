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

// jclass MathData extends Object
// jfield MathData EQUALS PLUS GREATER_THAN MINUS DIVIDE MULTIPLY
var MathData__sinit int64 = 0
var MathData__sv_instance int64 = 0
func MathData__sget_instance() int64 {
    MathData__clinit()
    return MathData__sv_instance
    return 0
}
func MathData__sset_instance(v int64) int64 {
    MathData__clinit()
    MathData__sv_instance = v
    return v
    return 0
}
func MathData__clinit() int64 {
    if (MathData__sinit != 0) {
        return 0
    }
    MathData__sinit = 1
    Object__clinit()
    MathData__sv_instance = MathData__new_0()
    return 0
    return 0
}
func MathData__initFields(this int64) int64 {
    MathData__uset_PLUS(this, jr_literal(&jls_cd8cecbd607d, "+"))
    if (jexc != 0) {
        return 0
    }
    MathData__uset_GREATER_THAN(this, jr_literal(&jls_536e5a433e1e, ">"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MathData__s_getInstance_0() int64 {
    MathData__clinit()
        return MathData__sget_instance()
    return 0
    return 0
}
func MathData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    MathData__initFields(this)
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        MathData__uset_EQUALS(this, jgetf_EQUALS(l_commonSeps))
        MathData__uset_MINUS(this, jgetf_DASH(l_commonSeps))
        MathData__uset_DIVIDE(this, jgetf_FORWARD_SLASH(l_commonSeps))
        MathData__uset_MULTIPLY(this, jgetf_STAR(CommonPhoneStrings__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MathData__new_0() int64 {
    MathData__clinit()
    var this int64 = jnew(jcid_MathData, jsize_MathData)
    _ = this
    MathData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_cd8cecbd607d int64 = 0
var jls_536e5a433e1e int64 = 0

