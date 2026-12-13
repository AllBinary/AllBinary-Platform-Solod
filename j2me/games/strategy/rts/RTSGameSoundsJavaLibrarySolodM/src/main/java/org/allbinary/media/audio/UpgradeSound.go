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

// jclass UpgradeSound extends CompositeSound
var UpgradeSound__sinit int64 = 0
var UpgradeSound__sv_soundInterface int64 = 0
func UpgradeSound__sget_soundInterface() int64 {
    UpgradeSound__clinit()
    return UpgradeSound__sv_soundInterface
    return 0
}
func UpgradeSound__sset_soundInterface(v int64) int64 {
    UpgradeSound__clinit()
    UpgradeSound__sv_soundInterface = v
    return v
    return 0
}
func UpgradeSound__clinit() int64 {
    if (UpgradeSound__sinit != 0) {
        return 0
    }
    UpgradeSound__sinit = 1
    CompositeSound__clinit()
    UpgradeSound__sv_soundInterface = UpgradeSound__new_0()
    return 0
    return 0
}
func UpgradeSound__initFields(this int64) int64 {
    return 0
    return 0
}
func UpgradeSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_8a33493ded21, "resource:/wav/upgrade.wav"))
        if (jexc != 0) {
    return 0
    }
        UpgradeSound__initFields(this)
    return 0
    return 0
}
func UpgradeSound__new_0() int64 {
    UpgradeSound__clinit()
    var this int64 = jnew(jcid_UpgradeSound, jsize_UpgradeSound)
    _ = this
    UpgradeSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpgradeSound__s_getInstance_0() int64 {
    UpgradeSound__clinit()
        return UpgradeSound__sget_soundInterface()
    return 0
    return 0
}
var jls_8a33493ded21 int64 = 0

