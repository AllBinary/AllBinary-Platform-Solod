// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
//  
// By agreeing to this license you and any business entity you represent are 
// legally bound to the AllBinary Open License Version 1 legal agreement. 
//  
// You may obtain the AllBinary Open License Version 1 legal agreement from 
// AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
//  
// Created By: Travis Berthelot  
// Generated Code Do Not Modify
// jpackage org.allbinary.media.audio

// jclass AttackSound extends CompositeSound
var AttackSound__sinit int64 = 0
var AttackSound__sv_soundInterface int64 = 0
func AttackSound__sget_soundInterface() int64 {
    AttackSound__clinit()
    return AttackSound__sv_soundInterface
    return 0
}
func AttackSound__sset_soundInterface(v int64) int64 {
    AttackSound__clinit()
    AttackSound__sv_soundInterface = v
    return v
    return 0
}
func AttackSound__clinit() int64 {
    if (AttackSound__sinit != 0) {
        return 0
    }
    AttackSound__sinit = 1
    CompositeSound__clinit()
    AttackSound__sv_soundInterface = AttackSound__new_0()
    return 0
    return 0
}
func AttackSound__initFields(this int64) int64 {
    return 0
    return 0
}
func AttackSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_21076721035a, "resource:/wav/attack.wav"))
        if (jexc != 0) {
    return 0
    }
        AttackSound__initFields(this)
    return 0
    return 0
}
func AttackSound__new_0() int64 {
    AttackSound__clinit()
    var this int64 = jnew(jcid_AttackSound, jsize_AttackSound)
    _ = this
    AttackSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AttackSound__s_getInstance_0() int64 {
    AttackSound__clinit()
        return AttackSound__sget_soundInterface()
    return 0
    return 0
}
var jls_21076721035a int64 = 0

