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
// jpackage org.allbinary.game.layer.waypoint.event

// jclass WaypointEventHandler extends BasicEventHandler
var WaypointEventHandler__sinit int64 = 0
func WaypointEventHandler__clinit() int64 {
    if (WaypointEventHandler__sinit != 0) {
        return 0
    }
    WaypointEventHandler__sinit = 1
    BasicEventHandler__clinit()
    return 0
    return 0
}
func WaypointEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func WaypointEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    WaypointEventHandler__initFields(this)
    return 0
    return 0
}
func WaypointEventHandler__new_0() int64 {
    WaypointEventHandler__clinit()
    var this int64 = jnew(jcid_WaypointEventHandler, jsize_WaypointEventHandler)
    _ = this
    WaypointEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_waypointEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_waypointEventListenerInterface
        jm_onWaypointEvent_1__hO__xRTSLayerEvent(l_waypointEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

