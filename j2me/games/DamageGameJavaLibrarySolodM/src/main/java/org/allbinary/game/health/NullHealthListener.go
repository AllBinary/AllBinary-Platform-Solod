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
// jpackage org.allbinary.game.health

// jclass NullHealthListener extends Object implements HealthListenerInterface
var NullHealthListener__sinit int64 = 0
var NullHealthListener__sv_NULL_HEALTH_LISTENER int64 = 0
func NullHealthListener__sget_NULL_HEALTH_LISTENER() int64 {
    NullHealthListener__clinit()
    return NullHealthListener__sv_NULL_HEALTH_LISTENER
    return 0
}
func NullHealthListener__sset_NULL_HEALTH_LISTENER(v int64) int64 {
    NullHealthListener__clinit()
    NullHealthListener__sv_NULL_HEALTH_LISTENER = v
    return v
    return 0
}
func NullHealthListener__clinit() int64 {
    if (NullHealthListener__sinit != 0) {
        return 0
    }
    NullHealthListener__sinit = 1
    Object__clinit()
    NullHealthListener__sv_NULL_HEALTH_LISTENER = NullHealthListener__new_0()
    return 0
    return 0
}
func NullHealthListener__initFields(this int64) int64 {
    return 0
    return 0
}
func NullHealthListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullHealthListener__initFields(this)
    return 0
}
func NullHealthListener__new_0() int64 {
    NullHealthListener__clinit()
    var this int64 = jnew(jcid_NullHealthListener, jsize_NullHealthListener)
    _ = this
    NullHealthListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullHealthListener__m_onHealthChange_0(this int64) int64 {
    return 0
    return 0
}

