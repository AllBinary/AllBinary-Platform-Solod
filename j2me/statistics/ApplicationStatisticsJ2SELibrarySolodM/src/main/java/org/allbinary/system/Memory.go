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
// jpackage org.allbinary.system

// jclass Memory extends Object
var Memory__sinit int64 = 0
func Memory__clinit() int64 {
    if (Memory__sinit != 0) {
        return 0
    }
    Memory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Memory__initFields(this int64) int64 {
    return 0
    return 0
}
func Memory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return Memory__initFields(this)
    return 0
}
func Memory__new_0() int64 {
    Memory__clinit()
    var this int64 = jnew(jcid_Memory, jsize_Memory)
    _ = this
    Memory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Memory__s_getInfo_0() int64 {
    Memory__clinit()
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_50deb6c95f51, "Memory: Free: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, jm_freeMemory_0(Runtime__s_getRuntime_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_509834c152d7, " Max: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, jm_maxMemory_0(Runtime__s_getRuntime_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f0d90f878ec, " Total: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, jm_totalMemory_0(Runtime__s_getRuntime_0()))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_50deb6c95f51 int64 = 0
var jls_509834c152d7 int64 = 0
var jls_7f0d90f878ec int64 = 0

