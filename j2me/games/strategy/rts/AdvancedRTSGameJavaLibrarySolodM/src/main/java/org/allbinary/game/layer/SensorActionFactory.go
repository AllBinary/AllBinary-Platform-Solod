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

// jclass SensorActionFactory extends Object
// jfield SensorActionFactory ATTACK EVADE
var SensorActionFactory__sinit int64 = 0
var SensorActionFactory__sv_instance int64 = 0
func SensorActionFactory__sget_instance() int64 {
    SensorActionFactory__clinit()
    return SensorActionFactory__sv_instance
    return 0
}
func SensorActionFactory__sset_instance(v int64) int64 {
    SensorActionFactory__clinit()
    SensorActionFactory__sv_instance = v
    return v
    return 0
}
func SensorActionFactory__clinit() int64 {
    if (SensorActionFactory__sinit != 0) {
        return 0
    }
    SensorActionFactory__sinit = 1
    Object__clinit()
    SensorActionFactory__sv_instance = SensorActionFactory__new_0()
    return 0
    return 0
}
func SensorActionFactory__initFields(this int64) int64 {
    SensorActionFactory__uset_ATTACK(this, SensorAction__new_1(jr_literal(&jls_219cd851dcbb, "Attack")))
    if (jexc != 0) {
        return 0
    }
    SensorActionFactory__uset_EVADE(this, SensorAction__new_1(jr_literal(&jls_fed6fd7a39f1, "Evade")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SensorActionFactory__s_getInstance_0() int64 {
    SensorActionFactory__clinit()
        return SensorActionFactory__sget_instance()
    return 0
    return 0
}
func SensorActionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SensorActionFactory__initFields(this)
    return 0
    return 0
}
func SensorActionFactory__new_0() int64 {
    SensorActionFactory__clinit()
    var this int64 = jnew(jcid_SensorActionFactory, jsize_SensorActionFactory)
    _ = this
    SensorActionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_219cd851dcbb int64 = 0
var jls_fed6fd7a39f1 int64 = 0

