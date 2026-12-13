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

// jclass NullInitUpdatePaintable extends InitUpdatePaintable
var NullInitUpdatePaintable__sinit int64 = 0
var NullInitUpdatePaintable__sv_SINGLETON int64 = 0
func NullInitUpdatePaintable__sget_SINGLETON() int64 {
    NullInitUpdatePaintable__clinit()
    return NullInitUpdatePaintable__sv_SINGLETON
    return 0
}
func NullInitUpdatePaintable__sset_SINGLETON(v int64) int64 {
    NullInitUpdatePaintable__clinit()
    NullInitUpdatePaintable__sv_SINGLETON = v
    return v
    return 0
}
func NullInitUpdatePaintable__clinit() int64 {
    if (NullInitUpdatePaintable__sinit != 0) {
        return 0
    }
    NullInitUpdatePaintable__sinit = 1
    InitUpdatePaintable__clinit()
    NullInitUpdatePaintable__sv_SINGLETON = NullInitUpdatePaintable__new_0()
    return 0
    return 0
}
func NullInitUpdatePaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func NullInitUpdatePaintable__init_0(this int64) int64 {
    InitUpdatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullInitUpdatePaintable__initFields(this)
    return 0
    return 0
}
func NullInitUpdatePaintable__new_0() int64 {
    NullInitUpdatePaintable__clinit()
    var this int64 = jnew(jcid_NullInitUpdatePaintable, jsize_NullInitUpdatePaintable)
    _ = this
    NullInitUpdatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullInitUpdatePaintable__s_getInstance_0() int64 {
    NullInitUpdatePaintable__clinit()
        return NullInitUpdatePaintable__sget_SINGLETON()
    return 0
    return 0
}

