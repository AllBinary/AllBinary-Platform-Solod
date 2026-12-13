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
// jpackage org.allbinary.thread

// jclass NullABRunnable extends ABRunnable
var NullABRunnable__sinit int64 = 0
var NullABRunnable__sv_instance int64 = 0
func NullABRunnable__sget_instance() int64 {
    NullABRunnable__clinit()
    return NullABRunnable__sv_instance
    return 0
}
func NullABRunnable__sset_instance(v int64) int64 {
    NullABRunnable__clinit()
    NullABRunnable__sv_instance = v
    return v
    return 0
}
func NullABRunnable__clinit() int64 {
    if (NullABRunnable__sinit != 0) {
        return 0
    }
    NullABRunnable__sinit = 1
    ABRunnable__clinit()
    NullABRunnable__sv_instance = NullABRunnable__new_0()
    return 0
    return 0
}
func NullABRunnable__initFields(this int64) int64 {
    return 0
    return 0
}
func NullABRunnable__init_0(this int64) int64 {
    ABRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullABRunnable__initFields(this)
    return 0
}
func NullABRunnable__new_0() int64 {
    NullABRunnable__clinit()
    var this int64 = jnew(jcid_NullABRunnable, jsize_NullABRunnable)
    _ = this
    NullABRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullABRunnable__s_getInstance_0() int64 {
    NullABRunnable__clinit()
        return NullABRunnable__sget_instance()
    return 0
    return 0
}
func NullABRunnable__m_isRunning_0(this int64) int64 {
        return 0
    return 0
    return 0
}

