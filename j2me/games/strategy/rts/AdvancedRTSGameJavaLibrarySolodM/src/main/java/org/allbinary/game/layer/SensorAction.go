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
// jpackage org.allbinary.game.layer

// jclass SensorAction extends Object
// jfield SensorAction name
var SensorAction__sinit int64 = 0
func SensorAction__clinit() int64 {
    if (SensorAction__sinit != 0) {
        return 0
    }
    SensorAction__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func SensorAction__initFields(this int64) int64 {
    return 0
    return 0
}
func SensorAction__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SensorAction__initFields(this)
        SensorAction__uset_name(this, l_name)
    return 0
    return 0
}
func SensorAction__new_1(p_name int64) int64 {
    SensorAction__clinit()
    var this int64 = jnew(jcid_SensorAction, jsize_SensorAction)
    _ = this
    SensorAction__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

