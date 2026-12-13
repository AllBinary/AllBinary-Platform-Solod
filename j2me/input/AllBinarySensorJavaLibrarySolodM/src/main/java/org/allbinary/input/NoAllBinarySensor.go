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
// jpackage org.allbinary.input

// jclass NoAllBinarySensor extends AllBinarySensor
var NoAllBinarySensor__sinit int64 = 0
var NoAllBinarySensor__sv_instance int64 = 0
func NoAllBinarySensor__sget_instance() int64 {
    NoAllBinarySensor__clinit()
    return NoAllBinarySensor__sv_instance
    return 0
}
func NoAllBinarySensor__sset_instance(v int64) int64 {
    NoAllBinarySensor__clinit()
    NoAllBinarySensor__sv_instance = v
    return v
    return 0
}
func NoAllBinarySensor__clinit() int64 {
    if (NoAllBinarySensor__sinit != 0) {
        return 0
    }
    NoAllBinarySensor__sinit = 1
    AllBinarySensor__clinit()
    NoAllBinarySensor__sv_instance = NoAllBinarySensor__new_0()
    return 0
    return 0
}
func NoAllBinarySensor__initFields(this int64) int64 {
    return 0
    return 0
}
func NoAllBinarySensor__s_getInstance_0() int64 {
    NoAllBinarySensor__clinit()
        return NoAllBinarySensor__sget_instance()
    return 0
    return 0
}
func NoAllBinarySensor__init_0(this int64) int64 {
    AllBinarySensor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NoAllBinarySensor__initFields(this)
    return 0
    return 0
}
func NoAllBinarySensor__new_0() int64 {
    NoAllBinarySensor__clinit()
    var this int64 = jnew(jcid_NoAllBinarySensor, jsize_NoAllBinarySensor)
    _ = this
    NoAllBinarySensor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

