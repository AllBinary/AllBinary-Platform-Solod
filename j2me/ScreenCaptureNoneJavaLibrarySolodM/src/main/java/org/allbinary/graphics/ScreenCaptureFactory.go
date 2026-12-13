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
// jpackage org.allbinary.graphics

// jclass ScreenCaptureFactory extends Object
var ScreenCaptureFactory__sinit int64 = 0
var ScreenCaptureFactory__sv_instance int64 = 0
func ScreenCaptureFactory__sget_instance() int64 {
    ScreenCaptureFactory__clinit()
    return ScreenCaptureFactory__sv_instance
    return 0
}
func ScreenCaptureFactory__sset_instance(v int64) int64 {
    ScreenCaptureFactory__clinit()
    ScreenCaptureFactory__sv_instance = v
    return v
    return 0
}
func ScreenCaptureFactory__clinit() int64 {
    if (ScreenCaptureFactory__sinit != 0) {
        return 0
    }
    ScreenCaptureFactory__sinit = 1
    Object__clinit()
    ScreenCaptureFactory__sv_instance = ScreenCaptureNoneFactory__s_getInstance_0()
    return 0
    return 0
}
func ScreenCaptureFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ScreenCaptureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ScreenCaptureFactory__initFields(this)
    return 0
}
func ScreenCaptureFactory__new_0() int64 {
    ScreenCaptureFactory__clinit()
    var this int64 = jnew(jcid_ScreenCaptureFactory, jsize_ScreenCaptureFactory)
    _ = this
    ScreenCaptureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScreenCaptureFactory__s_getInstance_0() int64 {
    ScreenCaptureFactory__clinit()
        return ScreenCaptureFactory__sget_instance()
    return 0
    return 0
}

