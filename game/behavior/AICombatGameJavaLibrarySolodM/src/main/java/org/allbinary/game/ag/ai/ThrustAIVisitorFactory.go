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
// jpackage org.allbinary.game.ag.ai

// jclass ThrustAIVisitorFactory extends Object
var ThrustAIVisitorFactory__sinit int64 = 0
var ThrustAIVisitorFactory__sv_instance int64 = 0
func ThrustAIVisitorFactory__sget_instance() int64 {
    ThrustAIVisitorFactory__clinit()
    return ThrustAIVisitorFactory__sv_instance
    return 0
}
func ThrustAIVisitorFactory__sset_instance(v int64) int64 {
    ThrustAIVisitorFactory__clinit()
    ThrustAIVisitorFactory__sv_instance = v
    return v
    return 0
}
func ThrustAIVisitorFactory__clinit() int64 {
    if (ThrustAIVisitorFactory__sinit != 0) {
        return 0
    }
    ThrustAIVisitorFactory__sinit = 1
    Object__clinit()
    ThrustAIVisitorFactory__sv_instance = ThrustAIVisitor__new_0()
    return 0
    return 0
}
func ThrustAIVisitorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ThrustAIVisitorFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThrustAIVisitorFactory__initFields(this)
    return 0
}
func ThrustAIVisitorFactory__new_0() int64 {
    ThrustAIVisitorFactory__clinit()
    var this int64 = jnew(jcid_ThrustAIVisitorFactory, jsize_ThrustAIVisitorFactory)
    _ = this
    ThrustAIVisitorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThrustAIVisitorFactory__s_getInstance_0() int64 {
    ThrustAIVisitorFactory__clinit()
        return ThrustAIVisitorFactory__sget_instance()
    return 0
    return 0
}

