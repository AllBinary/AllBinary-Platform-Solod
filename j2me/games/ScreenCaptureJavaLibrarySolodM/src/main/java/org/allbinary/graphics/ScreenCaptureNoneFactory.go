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

// jclass ScreenCaptureNoneFactory extends Object
var ScreenCaptureNoneFactory__sinit int64 = 0
var ScreenCaptureNoneFactory__sv_instance int64 = 0
func ScreenCaptureNoneFactory__sget_instance() int64 {
    ScreenCaptureNoneFactory__clinit()
    return ScreenCaptureNoneFactory__sv_instance
    return 0
}
func ScreenCaptureNoneFactory__sset_instance(v int64) int64 {
    ScreenCaptureNoneFactory__clinit()
    ScreenCaptureNoneFactory__sv_instance = v
    return v
    return 0
}
func ScreenCaptureNoneFactory__clinit() int64 {
    if (ScreenCaptureNoneFactory__sinit != 0) {
        return 0
    }
    ScreenCaptureNoneFactory__sinit = 1
    Object__clinit()
    ScreenCaptureNoneFactory__sv_instance = ScreenCapture__new_0()
    return 0
    return 0
}
func ScreenCaptureNoneFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ScreenCaptureNoneFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ScreenCaptureNoneFactory__initFields(this)
    return 0
}
func ScreenCaptureNoneFactory__new_0() int64 {
    ScreenCaptureNoneFactory__clinit()
    var this int64 = jnew(jcid_ScreenCaptureNoneFactory, jsize_ScreenCaptureNoneFactory)
    _ = this
    ScreenCaptureNoneFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScreenCaptureNoneFactory__s_getInstance_0() int64 {
    ScreenCaptureNoneFactory__clinit()
        return ScreenCaptureNoneFactory__sget_instance()
    return 0
    return 0
}

