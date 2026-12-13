// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.physics.velocity

// jclass NoDragVelocityBehavior extends VelocityBehaviorBase
var NoDragVelocityBehavior__sinit int64 = 0
var NoDragVelocityBehavior__sv_instance int64 = 0
func NoDragVelocityBehavior__sget_instance() int64 {
    NoDragVelocityBehavior__clinit()
    return NoDragVelocityBehavior__sv_instance
    return 0
}
func NoDragVelocityBehavior__sset_instance(v int64) int64 {
    NoDragVelocityBehavior__clinit()
    NoDragVelocityBehavior__sv_instance = v
    return v
    return 0
}
func NoDragVelocityBehavior__clinit() int64 {
    if (NoDragVelocityBehavior__sinit != 0) {
        return 0
    }
    NoDragVelocityBehavior__sinit = 1
    VelocityBehaviorBase__clinit()
    NoDragVelocityBehavior__sv_instance = NoDragVelocityBehavior__new_0()
    return 0
    return 0
}
func NoDragVelocityBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func NoDragVelocityBehavior__init_0(this int64) int64 {
    VelocityBehaviorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NoDragVelocityBehavior__initFields(this)
    return 0
}
func NoDragVelocityBehavior__new_0() int64 {
    NoDragVelocityBehavior__clinit()
    var this int64 = jnew(jcid_NoDragVelocityBehavior, jsize_NoDragVelocityBehavior)
    _ = this
    NoDragVelocityBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

