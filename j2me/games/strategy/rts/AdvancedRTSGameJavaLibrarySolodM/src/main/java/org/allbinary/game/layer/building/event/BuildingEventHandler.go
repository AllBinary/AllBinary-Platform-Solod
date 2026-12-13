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
// jpackage org.allbinary.game.layer.building.event

// jclass BuildingEventHandler extends BasicEventHandler
var BuildingEventHandler__sinit int64 = 0
var BuildingEventHandler__sv_eventHandler int64 = 0
func BuildingEventHandler__sget_eventHandler() int64 {
    BuildingEventHandler__clinit()
    return BuildingEventHandler__sv_eventHandler
    return 0
}
func BuildingEventHandler__sset_eventHandler(v int64) int64 {
    BuildingEventHandler__clinit()
    BuildingEventHandler__sv_eventHandler = v
    return v
    return 0
}
func BuildingEventHandler__clinit() int64 {
    if (BuildingEventHandler__sinit != 0) {
        return 0
    }
    BuildingEventHandler__sinit = 1
    BasicEventHandler__clinit()
    BuildingEventHandler__sv_eventHandler = BuildingEventHandler__new_0()
    return 0
    return 0
}
func BuildingEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func BuildingEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BuildingEventHandler__initFields(this)
    return 0
    return 0
}
func BuildingEventHandler__new_0() int64 {
    BuildingEventHandler__clinit()
    var this int64 = jnew(jcid_BuildingEventHandler, jsize_BuildingEventHandler)
    _ = this
    BuildingEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingEventHandler__s_getInstance_0() int64 {
    BuildingEventHandler__clinit()
        return BuildingEventHandler__sget_eventHandler()
    return 0
    return 0
}
func BuildingEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_buildingEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_buildingEventListenerInterface
        jm_onBuildingEvent_1__hO__xRTSLayerEvent(l_buildingEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

