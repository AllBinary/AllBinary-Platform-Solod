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
// jpackage org.allbinary.game.identification

// jclass GroupCommonFactory extends Object
// jfield GroupCommonFactory ID GROUP_NAME_LABEL ID_LABEL ADDING_LABEL TO_LABEL
var GroupCommonFactory__sinit int64 = 0
var GroupCommonFactory__sv_instance int64 = 0
func GroupCommonFactory__sget_instance() int64 {
    GroupCommonFactory__clinit()
    return GroupCommonFactory__sv_instance
    return 0
}
func GroupCommonFactory__sset_instance(v int64) int64 {
    GroupCommonFactory__clinit()
    GroupCommonFactory__sv_instance = v
    return v
    return 0
}
func GroupCommonFactory__clinit() int64 {
    if (GroupCommonFactory__sinit != 0) {
        return 0
    }
    GroupCommonFactory__sinit = 1
    Object__clinit()
    GroupCommonFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func GroupCommonFactory__initFields(this int64) int64 {
    GroupCommonFactory__uset_ID(this, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 10))
    if (jexc != 0) {
        return 0
    }
    GroupCommonFactory__uset_GROUP_NAME_LABEL(this, jr_literal(&jls_285a957a0e6c, "Group Name: "))
    if (jexc != 0) {
        return 0
    }
    GroupCommonFactory__uset_ID_LABEL(this, jr_literal(&jls_15e1214e4f35, " Id: "))
    if (jexc != 0) {
        return 0
    }
    GroupCommonFactory__uset_ADDING_LABEL(this, jr_literal(&jls_d5b2fbc139ce, "Adding: "))
    if (jexc != 0) {
        return 0
    }
    GroupCommonFactory__uset_TO_LABEL(this, jr_literal(&jls_61b738b17322, " to: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GroupCommonFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GroupCommonFactory__initFields(this)
    return 0
}
func GroupCommonFactory__new_0() int64 {
    GroupCommonFactory__clinit()
    var this int64 = jnew(jcid_GroupCommonFactory, jsize_GroupCommonFactory)
    _ = this
    GroupCommonFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GroupCommonFactory__s_getInstance_0() int64 {
    GroupCommonFactory__clinit()
        if jt(jb(GroupCommonFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            GroupCommonFactory__sset_instance(GroupCommonFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return GroupCommonFactory__sget_instance()
    return 0
    return 0
}
var jls_285a957a0e6c int64 = 0
var jls_15e1214e4f35 int64 = 0
var jls_d5b2fbc139ce int64 = 0
var jls_61b738b17322 int64 = 0

