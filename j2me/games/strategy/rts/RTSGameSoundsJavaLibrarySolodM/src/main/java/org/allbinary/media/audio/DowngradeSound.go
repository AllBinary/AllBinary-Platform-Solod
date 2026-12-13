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

// jclass DowngradeSound extends CompositeSound
var DowngradeSound__sinit int64 = 0
var DowngradeSound__sv_soundInterface int64 = 0
func DowngradeSound__sget_soundInterface() int64 {
    DowngradeSound__clinit()
    return DowngradeSound__sv_soundInterface
    return 0
}
func DowngradeSound__sset_soundInterface(v int64) int64 {
    DowngradeSound__clinit()
    DowngradeSound__sv_soundInterface = v
    return v
    return 0
}
func DowngradeSound__clinit() int64 {
    if (DowngradeSound__sinit != 0) {
        return 0
    }
    DowngradeSound__sinit = 1
    CompositeSound__clinit()
    DowngradeSound__sv_soundInterface = DowngradeSound__new_0()
    return 0
    return 0
}
func DowngradeSound__initFields(this int64) int64 {
    return 0
    return 0
}
func DowngradeSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_d0acbb0d24c7, "resource:/wav/downgrade.wav"))
        if (jexc != 0) {
    return 0
    }
        DowngradeSound__initFields(this)
    return 0
    return 0
}
func DowngradeSound__new_0() int64 {
    DowngradeSound__clinit()
    var this int64 = jnew(jcid_DowngradeSound, jsize_DowngradeSound)
    _ = this
    DowngradeSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DowngradeSound__s_getInstance_0() int64 {
    DowngradeSound__clinit()
        return DowngradeSound__sget_soundInterface()
    return 0
    return 0
}
var jls_d0acbb0d24c7 int64 = 0

