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

// jclass ScaleFactorFactory extends Object
// jfield ScaleFactorFactory DEFAULT_SCALE_FACTOR DEFAULT_SCALE_VALUE
var ScaleFactorFactory__sinit int64 = 0
var ScaleFactorFactory__sv_instance int64 = 0
func ScaleFactorFactory__sget_instance() int64 {
    ScaleFactorFactory__clinit()
    return ScaleFactorFactory__sv_instance
    return 0
}
func ScaleFactorFactory__sset_instance(v int64) int64 {
    ScaleFactorFactory__clinit()
    ScaleFactorFactory__sv_instance = v
    return v
    return 0
}
func ScaleFactorFactory__clinit() int64 {
    if (ScaleFactorFactory__sinit != 0) {
        return 0
    }
    ScaleFactorFactory__sinit = 1
    Object__clinit()
    ScaleFactorFactory__sv_instance = ScaleFactorFactory__new_0()
    return 0
    return 0
}
func ScaleFactorFactory__initFields(this int64) int64 {
    ScaleFactorFactory__uset_DEFAULT_SCALE_FACTOR(this, 10)
    if (jexc != 0) {
        return 0
    }
    ScaleFactorFactory__uset_DEFAULT_SCALE_VALUE(this, 1024)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScaleFactorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ScaleFactorFactory__initFields(this)
    return 0
}
func ScaleFactorFactory__new_0() int64 {
    ScaleFactorFactory__clinit()
    var this int64 = jnew(jcid_ScaleFactorFactory, jsize_ScaleFactorFactory)
    _ = this
    ScaleFactorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScaleFactorFactory__s_getInstance_0() int64 {
    ScaleFactorFactory__clinit()
        return ScaleFactorFactory__sget_instance()
    return 0
    return 0
}

