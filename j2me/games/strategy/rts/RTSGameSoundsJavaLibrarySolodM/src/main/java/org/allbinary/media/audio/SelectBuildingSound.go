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

// jclass SelectBuildingSound extends CompositeSound
var SelectBuildingSound__sinit int64 = 0
var SelectBuildingSound__sv_soundInterface int64 = 0
func SelectBuildingSound__sget_soundInterface() int64 {
    SelectBuildingSound__clinit()
    return SelectBuildingSound__sv_soundInterface
    return 0
}
func SelectBuildingSound__sset_soundInterface(v int64) int64 {
    SelectBuildingSound__clinit()
    SelectBuildingSound__sv_soundInterface = v
    return v
    return 0
}
func SelectBuildingSound__clinit() int64 {
    if (SelectBuildingSound__sinit != 0) {
        return 0
    }
    SelectBuildingSound__sinit = 1
    CompositeSound__clinit()
    SelectBuildingSound__sv_soundInterface = SelectBuildingSound__new_0()
    return 0
    return 0
}
func SelectBuildingSound__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectBuildingSound__init_0(this int64) int64 {
        CompositeSound__init_1(this, jr_literal(&jls_56b7b447f329, "resource:/wav/select_building.wav"))
        if (jexc != 0) {
    return 0
    }
        SelectBuildingSound__initFields(this)
    return 0
    return 0
}
func SelectBuildingSound__new_0() int64 {
    SelectBuildingSound__clinit()
    var this int64 = jnew(jcid_SelectBuildingSound, jsize_SelectBuildingSound)
    _ = this
    SelectBuildingSound__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectBuildingSound__s_getInstance_0() int64 {
    SelectBuildingSound__clinit()
        return SelectBuildingSound__sget_soundInterface()
    return 0
    return 0
}
var jls_56b7b447f329 int64 = 0

