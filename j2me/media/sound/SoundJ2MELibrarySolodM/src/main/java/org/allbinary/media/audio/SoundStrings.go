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
// jpackage org.allbinary.media.audio

// jclass SoundStrings extends Object
// jfield SoundStrings STOP_ALL CLOSE_ALL SOUND INIT_SOUND STOPPING_SOUND CLOSING_SOUND
var SoundStrings__sinit int64 = 0
var SoundStrings__sv_instance int64 = 0
func SoundStrings__sget_instance() int64 {
    SoundStrings__clinit()
    return SoundStrings__sv_instance
    return 0
}
func SoundStrings__sset_instance(v int64) int64 {
    SoundStrings__clinit()
    SoundStrings__sv_instance = v
    return v
    return 0
}
func SoundStrings__clinit() int64 {
    if (SoundStrings__sinit != 0) {
        return 0
    }
    SoundStrings__sinit = 1
    Object__clinit()
    SoundStrings__sv_instance = SoundStrings__new_0()
    return 0
    return 0
}
func SoundStrings__initFields(this int64) int64 {
    SoundStrings__uset_STOP_ALL(this, jr_literal(&jls_d2d0dd9db969, "stopAll"))
    if (jexc != 0) {
        return 0
    }
    SoundStrings__uset_CLOSE_ALL(this, jr_literal(&jls_318715675d89, "closeAll"))
    if (jexc != 0) {
        return 0
    }
    SoundStrings__uset_SOUND(this, jr_literal(&jls_54f68bdbd2a0, " Sound: "))
    if (jexc != 0) {
        return 0
    }
    SoundStrings__uset_INIT_SOUND(this, jr_literal(&jls_7cf5c80ce53e, "Initializing Sound: "))
    if (jexc != 0) {
        return 0
    }
    SoundStrings__uset_STOPPING_SOUND(this, jr_literal(&jls_3c1e2ad6574a, "Stopping Sound: "))
    if (jexc != 0) {
        return 0
    }
    SoundStrings__uset_CLOSING_SOUND(this, jr_literal(&jls_4b7c5bba80b1, "Closing Sound: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SoundStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SoundStrings__initFields(this)
    return 0
}
func SoundStrings__new_0() int64 {
    SoundStrings__clinit()
    var this int64 = jnew(jcid_SoundStrings, jsize_SoundStrings)
    _ = this
    SoundStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SoundStrings__s_getInstance_0() int64 {
    SoundStrings__clinit()
        return SoundStrings__sget_instance()
    return 0
    return 0
}
var jls_d2d0dd9db969 int64 = 0
var jls_318715675d89 int64 = 0
var jls_54f68bdbd2a0 int64 = 0
var jls_7cf5c80ce53e int64 = 0
var jls_3c1e2ad6574a int64 = 0
var jls_4b7c5bba80b1 int64 = 0

