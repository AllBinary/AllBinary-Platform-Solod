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
// jpackage org.allbinary.ag.weapon.media.audio

// jclass DropWeaponSound extends CompositeSound
var DropWeaponSound__sinit int64 = 0
var DropWeaponSound__sv_soundInterface int64 = 0
func DropWeaponSound__sget_soundInterface() int64 {
    DropWeaponSound__clinit()
    return DropWeaponSound__sv_soundInterface
    return 0
}
func DropWeaponSound__sset_soundInterface(v int64) int64 {
    DropWeaponSound__clinit()
    DropWeaponSound__sv_soundInterface = v
    return v
    return 0
}
func DropWeaponSound__clinit() int64 {
    if (DropWeaponSound__sinit != 0) {
        return 0
    }
    DropWeaponSound__sinit = 1
    CompositeSound__clinit()
    DropWeaponSound__sv_soundInterface = DropWeaponSound__new_0()
    return 0
    return 0
}
func DropWeaponSound__initFields(this int64) int64 {
    return 0
    return 0
}
func DropWeaponSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_9e8dc72f2319, "resource:/wav/mine.wav"))
        if (jexc != 0) {
    return 0
    }
        DropWeaponSound__initFields(this)
    return 0
    return 0
}
func DropWeaponSound__new_0() int64 {
    DropWeaponSound__clinit()
    var this int64 = jnew(jcid_DropWeaponSound, jsize_DropWeaponSound)
    _ = this
    DropWeaponSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DropWeaponSound__s_getInstance_0() int64 {
    DropWeaponSound__clinit()
        return DropWeaponSound__sget_soundInterface()
    return 0
    return 0
}
var jls_9e8dc72f2319 int64 = 0

