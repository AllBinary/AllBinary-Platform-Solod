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

// jclass BuildingSound extends CompositeSound
var BuildingSound__sinit int64 = 0
var BuildingSound__sv_soundInterface int64 = 0
func BuildingSound__sget_soundInterface() int64 {
    BuildingSound__clinit()
    return BuildingSound__sv_soundInterface
    return 0
}
func BuildingSound__sset_soundInterface(v int64) int64 {
    BuildingSound__clinit()
    BuildingSound__sv_soundInterface = v
    return v
    return 0
}
func BuildingSound__clinit() int64 {
    if (BuildingSound__sinit != 0) {
        return 0
    }
    BuildingSound__sinit = 1
    CompositeSound__clinit()
    BuildingSound__sv_soundInterface = BuildingSound__new_0()
    return 0
    return 0
}
func BuildingSound__initFields(this int64) int64 {
    return 0
    return 0
}
func BuildingSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_40e9326a4241, "resource:/wav/building.wav"))
        if (jexc != 0) {
    return 0
    }
        BuildingSound__initFields(this)
    return 0
    return 0
}
func BuildingSound__new_0() int64 {
    BuildingSound__clinit()
    var this int64 = jnew(jcid_BuildingSound, jsize_BuildingSound)
    _ = this
    BuildingSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingSound__s_getInstance_0() int64 {
    BuildingSound__clinit()
        return BuildingSound__sget_soundInterface()
    return 0
    return 0
}
var jls_40e9326a4241 int64 = 0

