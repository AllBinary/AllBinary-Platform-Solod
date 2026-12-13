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

// jclass FireworksSound extends CompositeSound
var FireworksSound__sinit int64 = 0
var FireworksSound__sv_soundInterface int64 = 0
func FireworksSound__sget_soundInterface() int64 {
    FireworksSound__clinit()
    return FireworksSound__sv_soundInterface
    return 0
}
func FireworksSound__sset_soundInterface(v int64) int64 {
    FireworksSound__clinit()
    FireworksSound__sv_soundInterface = v
    return v
    return 0
}
func FireworksSound__clinit() int64 {
    if (FireworksSound__sinit != 0) {
        return 0
    }
    FireworksSound__sinit = 1
    CompositeSound__clinit()
    FireworksSound__sv_soundInterface = FireworksSound__new_0()
    return 0
    return 0
}
func FireworksSound__initFields(this int64) int64 {
    return 0
    return 0
}
func FireworksSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_654ed975ce1d, "resource:/wav/fireworks.wav"))
        if (jexc != 0) {
    return 0
    }
        FireworksSound__initFields(this)
    return 0
    return 0
}
func FireworksSound__new_0() int64 {
    FireworksSound__clinit()
    var this int64 = jnew(jcid_FireworksSound, jsize_FireworksSound)
    _ = this
    FireworksSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FireworksSound__s_getInstance_0() int64 {
    FireworksSound__clinit()
        return FireworksSound__sget_soundInterface()
    return 0
    return 0
}
var jls_654ed975ce1d int64 = 0

