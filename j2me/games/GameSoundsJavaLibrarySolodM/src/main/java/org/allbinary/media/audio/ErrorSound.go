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
// jpackage org.allbinary.media.audio

// jclass ErrorSound extends CompositeSound
var ErrorSound__sinit int64 = 0
var ErrorSound__sv_soundInterface int64 = 0
func ErrorSound__sget_soundInterface() int64 {
    ErrorSound__clinit()
    return ErrorSound__sv_soundInterface
    return 0
}
func ErrorSound__sset_soundInterface(v int64) int64 {
    ErrorSound__clinit()
    ErrorSound__sv_soundInterface = v
    return v
    return 0
}
func ErrorSound__clinit() int64 {
    if (ErrorSound__sinit != 0) {
        return 0
    }
    ErrorSound__sinit = 1
    CompositeSound__clinit()
    ErrorSound__sv_soundInterface = ErrorSound__new_0()
    return 0
    return 0
}
func ErrorSound__initFields(this int64) int64 {
    return 0
    return 0
}
func ErrorSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_a48975bd90ae, "resource:/wav/error.wav"))
        if (jexc != 0) {
    return 0
    }
        ErrorSound__initFields(this)
    return 0
    return 0
}
func ErrorSound__new_0() int64 {
    ErrorSound__clinit()
    var this int64 = jnew(jcid_ErrorSound, jsize_ErrorSound)
    _ = this
    ErrorSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ErrorSound__s_getInstance_0() int64 {
    ErrorSound__clinit()
        return ErrorSound__sget_soundInterface()
    return 0
    return 0
}
var jls_a48975bd90ae int64 = 0

