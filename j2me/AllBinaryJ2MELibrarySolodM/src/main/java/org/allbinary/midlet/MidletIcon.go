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
// jpackage org.allbinary.midlet

// jclass MidletIcon extends Object
var MidletIcon__sinit int64 = 0
var MidletIcon__sv_RESOURCE int64 = 0
func MidletIcon__sget_RESOURCE() int64 {
    MidletIcon__clinit()
    return MidletIcon__sv_RESOURCE
    return 0
}
func MidletIcon__sset_RESOURCE(v int64) int64 {
    MidletIcon__clinit()
    MidletIcon__sv_RESOURCE = v
    return v
    return 0
}
func MidletIcon__clinit() int64 {
    if (MidletIcon__sinit != 0) {
        return 0
    }
    MidletIcon__sinit = 1
    Object__clinit()
    MidletIcon__sv_RESOURCE = jr_literal(&jls_329e57dfcc3f, "icon")
    return 0
    return 0
}
func MidletIcon__initFields(this int64) int64 {
    return 0
    return 0
}
func MidletIcon__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MidletIcon__initFields(this)
    return 0
}
func MidletIcon__new_0() int64 {
    MidletIcon__clinit()
    var this int64 = jnew(jcid_MidletIcon, jsize_MidletIcon)
    _ = this
    MidletIcon__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_329e57dfcc3f int64 = 0

