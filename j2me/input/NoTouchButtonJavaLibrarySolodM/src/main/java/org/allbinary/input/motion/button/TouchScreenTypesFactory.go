// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.input.motion.button

// jclass TouchScreenTypesFactory extends Object
// jfield TouchScreenTypesFactory FINGER NOTOUCH STYLUS UNDEFINED
var TouchScreenTypesFactory__sinit int64 = 0
var TouchScreenTypesFactory__sv_instance int64 = 0
func TouchScreenTypesFactory__sget_instance() int64 {
    TouchScreenTypesFactory__clinit()
    return TouchScreenTypesFactory__sv_instance
    return 0
}
func TouchScreenTypesFactory__sset_instance(v int64) int64 {
    TouchScreenTypesFactory__clinit()
    TouchScreenTypesFactory__sv_instance = v
    return v
    return 0
}
func TouchScreenTypesFactory__clinit() int64 {
    if (TouchScreenTypesFactory__sinit != 0) {
        return 0
    }
    TouchScreenTypesFactory__sinit = 1
    Object__clinit()
    TouchScreenTypesFactory__sv_instance = TouchScreenTypesFactory__new_0()
    return 0
    return 0
}
func TouchScreenTypesFactory__initFields(this int64) int64 {
    TouchScreenTypesFactory__uset_FINGER(this, TouchScreenType__new_1(jr_literal(&jls_e383e39c9ce2, "Finger")))
    if (jexc != 0) {
        return 0
    }
    TouchScreenTypesFactory__uset_NOTOUCH(this, TouchScreenType__new_1(jr_literal(&jls_ae28c2705f53, "No Touch")))
    if (jexc != 0) {
        return 0
    }
    TouchScreenTypesFactory__uset_STYLUS(this, TouchScreenType__new_1(jr_literal(&jls_81913c2a94fe, "Stylus")))
    if (jexc != 0) {
        return 0
    }
    TouchScreenTypesFactory__uset_UNDEFINED(this, TouchScreenType__new_1(jr_literal(&jls_1592b6e8b895, "Undefined")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchScreenTypesFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TouchScreenTypesFactory__initFields(this)
    return 0
}
func TouchScreenTypesFactory__new_0() int64 {
    TouchScreenTypesFactory__clinit()
    var this int64 = jnew(jcid_TouchScreenTypesFactory, jsize_TouchScreenTypesFactory)
    _ = this
    TouchScreenTypesFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchScreenTypesFactory__s_getInstance_0() int64 {
    TouchScreenTypesFactory__clinit()
        return TouchScreenTypesFactory__sget_instance()
    return 0
    return 0
}
var jls_e383e39c9ce2 int64 = 0
var jls_ae28c2705f53 int64 = 0
var jls_81913c2a94fe int64 = 0
var jls_1592b6e8b895 int64 = 0

