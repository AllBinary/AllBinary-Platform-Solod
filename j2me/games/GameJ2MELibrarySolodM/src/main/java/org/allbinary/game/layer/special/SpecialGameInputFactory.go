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
// jpackage org.allbinary.game.layer.special

// jclass SpecialGameInputFactory extends Object
var SpecialGameInputFactory__sinit int64 = 0
var SpecialGameInputFactory__sv_NO_SPECIAL_GAME_INPUT int64 = 0
func SpecialGameInputFactory__sget_NO_SPECIAL_GAME_INPUT() int64 {
    SpecialGameInputFactory__clinit()
    return SpecialGameInputFactory__sv_NO_SPECIAL_GAME_INPUT
    return 0
}
func SpecialGameInputFactory__sset_NO_SPECIAL_GAME_INPUT(v int64) int64 {
    SpecialGameInputFactory__clinit()
    SpecialGameInputFactory__sv_NO_SPECIAL_GAME_INPUT = v
    return v
    return 0
}
func SpecialGameInputFactory__clinit() int64 {
    if (SpecialGameInputFactory__sinit != 0) {
        return 0
    }
    SpecialGameInputFactory__sinit = 1
    Object__clinit()
    SpecialGameInputFactory__sv_NO_SPECIAL_GAME_INPUT = SpecialGameInput__new_0()
    return 0
    return 0
}
func SpecialGameInputFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SpecialGameInputFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SpecialGameInputFactory__initFields(this)
    return 0
}
func SpecialGameInputFactory__new_0() int64 {
    SpecialGameInputFactory__clinit()
    var this int64 = jnew(jcid_SpecialGameInputFactory, jsize_SpecialGameInputFactory)
    _ = this
    SpecialGameInputFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

