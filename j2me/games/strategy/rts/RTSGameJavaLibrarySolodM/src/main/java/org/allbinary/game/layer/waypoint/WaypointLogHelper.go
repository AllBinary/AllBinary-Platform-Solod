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
// jpackage org.allbinary.game.layer.waypoint

// jclass WaypointLogHelper extends Object
var WaypointLogHelper__sinit int64 = 0
var WaypointLogHelper__sv_instance int64 = 0
func WaypointLogHelper__sget_instance() int64 {
    WaypointLogHelper__clinit()
    return WaypointLogHelper__sv_instance
    return 0
}
func WaypointLogHelper__sset_instance(v int64) int64 {
    WaypointLogHelper__clinit()
    WaypointLogHelper__sv_instance = v
    return v
    return 0
}
func WaypointLogHelper__clinit() int64 {
    if (WaypointLogHelper__sinit != 0) {
        return 0
    }
    WaypointLogHelper__sinit = 1
    Object__clinit()
    WaypointLogHelper__sv_instance = WaypointLogHelper__new_0()
    return 0
    return 0
}
func WaypointLogHelper__initFields(this int64) int64 {
    return 0
    return 0
}
func WaypointLogHelper__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WaypointLogHelper__initFields(this)
    return 0
}
func WaypointLogHelper__new_0() int64 {
    WaypointLogHelper__clinit()
    var this int64 = jnew(jcid_WaypointLogHelper, jsize_WaypointLogHelper)
    _ = this
    WaypointLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointLogHelper__s_getInstance_0() int64 {
    WaypointLogHelper__clinit()
        return WaypointLogHelper__sget_instance()
    return 0
    return 0
}
func WaypointLogHelper__m_onWaypointEvent_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
    return 0
    return 0
}
func WaypointLogHelper__m_addWaypointFromBuilding_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
    return 0
    return 0
}
func WaypointLogHelper__m_addWaypointFromBuildingList_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64, p_list int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
    var l_list int64 = p_list
    _ = l_list
    return 0
    return 0
}
func WaypointLogHelper__m_insertWaypoint_4__pOIOS(this int64, p_associatedAdvancedRTSGameLayer int64, p_index int64, p_rtsLayer int64, p_waypointName int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_index int64 = p_index
    _ = l_index
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
    var l_waypointName int64 = p_waypointName
    _ = l_waypointName
    return 0
    return 0
}
func WaypointLogHelper__m_insertWaypointList_5__pOIOSO(this int64, p_associatedAdvancedRTSGameLayer int64, p_index int64, p_rtsLayer int64, p_waypointName int64, p_list int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_index int64 = p_index
    _ = l_index
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
    var l_waypointName int64 = p_waypointName
    _ = l_waypointName
    var l_list int64 = p_list
    _ = l_list
    return 0
    return 0
}
func WaypointLogHelper__m_setRandomGeographicMapCellHistoryList_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_pathsList int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_pathsList int64 = p_pathsList
    _ = l_pathsList
    return 0
    return 0
}
func WaypointLogHelper__m_moveAwayFromBuilding_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    return 0
    return 0
}
func WaypointLogHelper__m_needToMove_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_unitWaypointBehavior int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_unitWaypointBehavior int64 = p_unitWaypointBehavior
    _ = l_unitWaypointBehavior
    return 0
    return 0
}
func WaypointLogHelper__m_setRandomGeographicMapCellHistory_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    return 0
    return 0
}
func WaypointLogHelper__m_setCurrentPathGeographicMapCellPosition_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_existingCurrentPathGeographicMapCellPosition int64, p_currentPathGeographicMapCellPosition int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_existingCurrentPathGeographicMapCellPosition int64 = p_existingCurrentPathGeographicMapCellPosition
    _ = l_existingCurrentPathGeographicMapCellPosition
    var l_currentPathGeographicMapCellPosition int64 = p_currentPathGeographicMapCellPosition
    _ = l_currentPathGeographicMapCellPosition
    return 0
    return 0
}
func WaypointLogHelper__m_setNextUnvisitedPathGeographicMapCellPosition_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_existingNextUnvisitedPathGeographicMapCellPosition int64, p_nextUnvisitedPathGeographicMapCellPosition int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_existingNextUnvisitedPathGeographicMapCellPosition int64 = p_existingNextUnvisitedPathGeographicMapCellPosition
    _ = l_existingNextUnvisitedPathGeographicMapCellPosition
    var l_nextUnvisitedPathGeographicMapCellPosition int64 = p_nextUnvisitedPathGeographicMapCellPosition
    _ = l_nextUnvisitedPathGeographicMapCellPosition
    return 0
    return 0
}

