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
// jpackage org.allbinary.logic.util.event

// jclass NullEventListener extends Object implements EventListenerInterface
var NullEventListener__sinit int64 = 0
var NullEventListener__sv_NULL_EVENT_LISTENER int64 = 0
func NullEventListener__sget_NULL_EVENT_LISTENER() int64 {
    NullEventListener__clinit()
    return NullEventListener__sv_NULL_EVENT_LISTENER
    return 0
}
func NullEventListener__sset_NULL_EVENT_LISTENER(v int64) int64 {
    NullEventListener__clinit()
    NullEventListener__sv_NULL_EVENT_LISTENER = v
    return v
    return 0
}
func NullEventListener__clinit() int64 {
    if (NullEventListener__sinit != 0) {
        return 0
    }
    NullEventListener__sinit = 1
    Object__clinit()
    NullEventListener__sv_NULL_EVENT_LISTENER = NullEventListener__new_0()
    return 0
    return 0
}
func NullEventListener__initFields(this int64) int64 {
    return 0
    return 0
}
func NullEventListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullEventListener__initFields(this)
    return 0
}
func NullEventListener__new_0() int64 {
    NullEventListener__clinit()
    var this int64 = jnew(jcid_NullEventListener, jsize_NullEventListener)
    _ = this
    NullEventListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullEventListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    return 0
    return 0
}

