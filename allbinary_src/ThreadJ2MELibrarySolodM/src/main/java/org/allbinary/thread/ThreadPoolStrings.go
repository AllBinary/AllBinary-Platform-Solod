// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.thread

// jclass ThreadPoolStrings extends Object
// jfield ThreadPoolStrings ADD_TASK START_TASK COMPLETE_TASK
var ThreadPoolStrings__sinit int64 = 0
var ThreadPoolStrings__sv_instance int64 = 0
func ThreadPoolStrings__sget_instance() int64 {
    ThreadPoolStrings__clinit()
    return ThreadPoolStrings__sv_instance
    return 0
}
func ThreadPoolStrings__sset_instance(v int64) int64 {
    ThreadPoolStrings__clinit()
    ThreadPoolStrings__sv_instance = v
    return v
    return 0
}
func ThreadPoolStrings__clinit() int64 {
    if (ThreadPoolStrings__sinit != 0) {
        return 0
    }
    ThreadPoolStrings__sinit = 1
    Object__clinit()
    ThreadPoolStrings__sv_instance = ThreadPoolStrings__new_0()
    return 0
    return 0
}
func ThreadPoolStrings__initFields(this int64) int64 {
    ThreadPoolStrings__uset_ADD_TASK(this, jr_literal(&jls_cb68fc578106, "addTask"))
    if (jexc != 0) {
        return 0
    }
    ThreadPoolStrings__uset_START_TASK(this, jr_literal(&jls_63ed08530a0e, "Started Task: "))
    if (jexc != 0) {
        return 0
    }
    ThreadPoolStrings__uset_COMPLETE_TASK(this, jr_literal(&jls_64305f36cc20, "Completed Task: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThreadPoolStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThreadPoolStrings__initFields(this)
    return 0
}
func ThreadPoolStrings__new_0() int64 {
    ThreadPoolStrings__clinit()
    var this int64 = jnew(jcid_ThreadPoolStrings, jsize_ThreadPoolStrings)
    _ = this
    ThreadPoolStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThreadPoolStrings__s_getInstance_0() int64 {
    ThreadPoolStrings__clinit()
        return ThreadPoolStrings__sget_instance()
    return 0
    return 0
}
var jls_cb68fc578106 int64 = 0
var jls_63ed08530a0e int64 = 0
var jls_64305f36cc20 int64 = 0

