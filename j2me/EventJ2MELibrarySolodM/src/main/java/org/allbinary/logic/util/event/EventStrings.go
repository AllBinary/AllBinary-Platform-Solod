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
// jpackage org.allbinary.logic.util.event

// jclass EventStrings extends Object
// jfield EventStrings PERFORMANCE_MESSAGE TOTAL_LISTENERS LISTENER_LABEL FIRE_EVENT
var EventStrings__sinit int64 = 0
var EventStrings__sv_instance int64 = 0
func EventStrings__sget_instance() int64 {
    EventStrings__clinit()
    return EventStrings__sv_instance
    return 0
}
func EventStrings__sset_instance(v int64) int64 {
    EventStrings__clinit()
    EventStrings__sv_instance = v
    return v
    return 0
}
func EventStrings__clinit() int64 {
    if (EventStrings__sinit != 0) {
        return 0
    }
    EventStrings__sinit = 1
    Object__clinit()
    EventStrings__sv_instance = EventStrings__new_0()
    return 0
    return 0
}
func EventStrings__initFields(this int64) int64 {
    EventStrings__uset_PERFORMANCE_MESSAGE(this, jr_literal(&jls_c9cbae0ff8de, "Use Custom onEvent Methods for needed optimization"))
    if (jexc != 0) {
        return 0
    }
    EventStrings__uset_TOTAL_LISTENERS(this, jr_literal(&jls_6a2633c29464, "Total Listeners: "))
    if (jexc != 0) {
        return 0
    }
    EventStrings__uset_LISTENER_LABEL(this, jr_literal(&jls_881ccf4ea768, " Listener: "))
    if (jexc != 0) {
        return 0
    }
    EventStrings__uset_FIRE_EVENT(this, jr_literal(&jls_314a1677c5ad, "fireEvent"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func EventStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return EventStrings__initFields(this)
    return 0
}
func EventStrings__new_0() int64 {
    EventStrings__clinit()
    var this int64 = jnew(jcid_EventStrings, jsize_EventStrings)
    _ = this
    EventStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func EventStrings__s_getInstance_0() int64 {
    EventStrings__clinit()
        return EventStrings__sget_instance()
    return 0
    return 0
}
var jls_c9cbae0ff8de int64 = 0
var jls_6a2633c29464 int64 = 0
var jls_881ccf4ea768 int64 = 0
var jls_314a1677c5ad int64 = 0

