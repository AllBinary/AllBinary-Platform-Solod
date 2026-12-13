// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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
// jpackage org.allbinary.game.layer.unit

// jclass UnitGameInputProcessor extends GameInputProcessor
// jfield UnitGameInputProcessor unitLayer
var UnitGameInputProcessor__sinit int64 = 0
func UnitGameInputProcessor__clinit() int64 {
    if (UnitGameInputProcessor__sinit != 0) {
        return 0
    }
    UnitGameInputProcessor__sinit = 1
    GameInputProcessor__clinit()
    return 0
    return 0
}
func UnitGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func UnitGameInputProcessor__init_1(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
    GameInputProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UnitGameInputProcessor__initFields(this)
        UnitGameInputProcessor__uset_unitLayer(this, l_unitLayer)
    return 0
    return 0
}
func UnitGameInputProcessor__new_1(p_unitLayer int64) int64 {
    UnitGameInputProcessor__clinit()
    var this int64 = jnew(jcid_UnitGameInputProcessor, jsize_UnitGameInputProcessor)
    _ = this
    UnitGameInputProcessor__init_1(this, p_unitLayer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

