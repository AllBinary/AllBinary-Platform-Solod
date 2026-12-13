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
// jpackage org.allbinary.graphics.paint

// jclass NullLocationPaintable extends LocationPaintable
var NullLocationPaintable__sinit int64 = 0
var NullLocationPaintable__sv_instanceC int64 = 0
func NullLocationPaintable__sget_instanceC() int64 {
    NullLocationPaintable__clinit()
    return NullLocationPaintable__sv_instanceC
    return 0
}
func NullLocationPaintable__sset_instanceC(v int64) int64 {
    NullLocationPaintable__clinit()
    NullLocationPaintable__sv_instanceC = v
    return v
    return 0
}
func NullLocationPaintable__clinit() int64 {
    if (NullLocationPaintable__sinit != 0) {
        return 0
    }
    NullLocationPaintable__sinit = 1
    LocationPaintable__clinit()
    NullLocationPaintable__sv_instanceC = NullLocationPaintable__new_0()
    return 0
    return 0
}
func NullLocationPaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func NullLocationPaintable__init_0(this int64) int64 {
    LocationPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullLocationPaintable__initFields(this)
    return 0
}
func NullLocationPaintable__new_0() int64 {
    NullLocationPaintable__clinit()
    var this int64 = jnew(jcid_NullLocationPaintable, jsize_NullLocationPaintable)
    _ = this
    NullLocationPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullLocationPaintable__s_getInstance_0() int64 {
    NullLocationPaintable__clinit()
        return NullLocationPaintable__sget_instanceC()
    return 0
    return 0
}

