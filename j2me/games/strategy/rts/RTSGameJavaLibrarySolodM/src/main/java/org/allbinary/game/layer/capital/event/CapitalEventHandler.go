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
// jpackage org.allbinary.game.layer.capital.event

// jclass CapitalEventHandler extends BasicEventHandler
var CapitalEventHandler__sinit int64 = 0
func CapitalEventHandler__clinit() int64 {
    if (CapitalEventHandler__sinit != 0) {
        return 0
    }
    CapitalEventHandler__sinit = 1
    BasicEventHandler__clinit()
    return 0
    return 0
}
func CapitalEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func CapitalEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CapitalEventHandler__initFields(this)
    return 0
    return 0
}
func CapitalEventHandler__new_0() int64 {
    CapitalEventHandler__clinit()
    var this int64 = jnew(jcid_CapitalEventHandler, jsize_CapitalEventHandler)
    _ = this
    CapitalEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CapitalEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_capitalEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_capitalEventListenerInterface
        jm_onCapitalChangeEvent_1__hO__xCapitalEvent(l_capitalEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

