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

// jclass WaypointBase extends Object implements EventListenerInterface
// jfield WaypointBase connectedWaypointList sound allBinaryGameLayerManagerP
var WaypointBase__sinit int64 = 0
var WaypointBase__sv_NULL_WAYPOINT_BASE int64 = 0
func WaypointBase__sget_NULL_WAYPOINT_BASE() int64 {
    WaypointBase__clinit()
    return WaypointBase__sv_NULL_WAYPOINT_BASE
    return 0
}
func WaypointBase__sset_NULL_WAYPOINT_BASE(v int64) int64 {
    WaypointBase__clinit()
    WaypointBase__sv_NULL_WAYPOINT_BASE = v
    return v
    return 0
}
func WaypointBase__clinit() int64 {
    if (WaypointBase__sinit != 0) {
        return 0
    }
    WaypointBase__sinit = 1
    Object__clinit()
    WaypointBase__sv_NULL_WAYPOINT_BASE = WaypointBase__new_1(NoSound__s_getInstance_0())
    return 0
    return 0
}
func WaypointBase__initFields(this int64) int64 {
    WaypointBase__uset_connectedWaypointList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    WaypointBase__uset_allBinaryGameLayerManagerP(this, AllBinaryGameLayerManager__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WaypointBase__init_1(this int64, p_sound int64) int64 {
    var l_sound int64 = p_sound
    _ = l_sound
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    WaypointBase__initFields(this)
        WaypointBase__uset_sound(this, l_sound)
    return 0
    return 0
}
func WaypointBase__new_1(p_sound int64) int64 {
    WaypointBase__clinit()
    var this int64 = jnew(jcid_WaypointBase, jsize_WaypointBase)
    _ = this
    WaypointBase__init_1(this, p_sound)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointBase__m_getSound_0(this int64) int64 {
        return WaypointBase__uget_sound(this)
    return 0
    return 0
}
func WaypointBase__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        WaypointBase__uset_allBinaryGameLayerManagerP(this, l_allBinaryGameLayerManager)
    return 0
    return 0
}
func WaypointBase__m_getConnectedWaypointList_0(this int64) int64 {
        return WaypointBase__uget_connectedWaypointList(this)
    return 0
    return 0
}
func WaypointBase__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointBase__m_getPathFindingInfo_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointBase__m_getPathsList_3__pOOO(this int64, p_geographicMapCellPosition int64, p_pathFindingInfo int64, p_multipassState int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_multipassState int64 = p_multipassState
    _ = l_multipassState
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointBase__m_getPathsListRunnable_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointBase__m_getPathsListFromCacheOnly_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointBase__m_visit_1__pO(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
    return 0
    return 0
}
func WaypointBase__m_reset_0(this int64) int64 {
    return 0
    return 0
}
func WaypointBase__m_getType_0(this int64) int64 {
        return 0
    return 0
    return 0
}

