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
// jpackage org.allbinary.game.layer.waypoint

// jclass WorkWaypoint extends Waypoint
var WorkWaypoint__sinit int64 = 0
var WorkWaypoint__sv_ID int64 = 0
func WorkWaypoint__sget_ID() int64 {
    WorkWaypoint__clinit()
    return WorkWaypoint__sv_ID
    return 0
}
func WorkWaypoint__sset_ID(v int64) int64 {
    WorkWaypoint__clinit()
    WorkWaypoint__sv_ID = v
    return v
    return 0
}
func WorkWaypoint__clinit() int64 {
    if (WorkWaypoint__sinit != 0) {
        return 0
    }
    WorkWaypoint__sinit = 1
    Waypoint__clinit()
    WorkWaypoint__sv_ID = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 25)
    return 0
    return 0
}
func WorkWaypoint__initFields(this int64) int64 {
    return 0
    return 0
}
func WorkWaypoint__init_1(this int64, p_ownerLayer int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
        Waypoint__init_2(this, l_ownerLayer, WorkSound__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        WorkWaypoint__initFields(this)
    return 0
    return 0
}
func WorkWaypoint__new_1(p_ownerLayer int64) int64 {
    WorkWaypoint__clinit()
    var this int64 = jnew(jcid_WorkWaypoint, jsize_WorkWaypoint)
    _ = this
    WorkWaypoint__init_1(this, p_ownerLayer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WorkWaypoint__m_visit_1__pO(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
        if jt(jb(jr_aget(jm_getGroupInterface_0(l_unitLayer), 0) != jr_aget(jm_getGroupInterface_0(WorkWaypoint__uget_ownerLayer(this)), 0))) {
            return 0
        }
        var l_size int64 = jm_size_0(jm_getConnectedWaypointList_0(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_size > 0)) {
            var l_occupyList int64 = jm_getOccupyingGeographicMapCellPositionList_0(jm_getGeographicMapCellPositionArea_0(WorkWaypoint__uget_ownerLayer(this)))
            _ = l_occupyList
            if (jexc != 0) {
    return 0
    }
            var l_outOfResources int64 = 1
            _ = l_outOfResources
            var l_geologicalGeographicMapCellPosition int64 = 0
            _ = l_geologicalGeographicMapCellPosition
            var l_geologicalResource int64 = 0
            _ = l_geologicalResource
            {
                var l_index int64 = jm_size_0(l_occupyList)
            _ = l_index
                var jfirst_N79346 bool = true
_ = jfirst_N79346
                for {
                    jfirst_N79346 = false
                    if (!jt(jb(jr_predec(&l_index) >= 0))) {
                        break
                    }
                l_geologicalGeographicMapCellPosition = jm_get_1__hI(l_occupyList, l_index)
                if (jexc != 0) {
    break
    }
                l_geologicalResource = jm_getGeologicalResource_0(l_geologicalGeographicMapCellPosition)
                if (jexc != 0) {
    break
    }
                if jt(jb(jm_getTotal_0(l_geologicalResource) >= 1)) {
                    l_outOfResources = 0
                    var l_maxResourceLoad int64 = jm_getMaxResourceLoad_0(l_unitLayer)
                    _ = l_maxResourceLoad
                    if (jexc != 0) {
    break
    }
                    jm_removeAt_1(l_geologicalResource, l_maxResourceLoad)
                    if (jexc != 0) {
    break
    }
                    jm_setLoad_1__hI(l_unitLayer, l_maxResourceLoad)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
            var l_waypointInfoHudPaintable int64 = jm_getHudPaintable_0(WorkWaypoint__uget_ownerLayer(this))
            _ = l_waypointInfoHudPaintable
            if (jexc != 0) {
    return 0
    }
            if jt(jb(WorkWaypoint__uget_ownerLayer(this) == jm_getRtsLayer_0(l_waypointInfoHudPaintable))) {
                jm_updateSelectionInfo_0(l_waypointInfoHudPaintable)
                if (jexc != 0) {
    return 0
    }
            }
            if jt(jnot(l_outOfResources)) {
                var l_unitWaypointBehavior int64 = jm_getWaypointBehavior_0(l_unitLayer)
                _ = l_unitWaypointBehavior
                if (jexc != 0) {
    return 0
    }
                var l_rtsLayer int64 = 0
                _ = l_rtsLayer
                for jt(jb(jm_size_0(jm_getConnectedWaypointList_0(this)) > 0)) {
                    l_rtsLayer = jm_get_1__hI(jm_getConnectedWaypointList_0(this), 0)
                    if (jexc != 0) {
    break
    }
                    if jt(jm_isDestroyed_0(l_rtsLayer)) {
                        jm_remove_1__hO__xRTSLayer(jm_getConnectedWaypointList_0(this), l_rtsLayer)
                        if (jexc != 0) {
    break
    }
                    } else {
                        jm_insertWaypoint_2__hIO__xint_RTSLayer(l_unitWaypointBehavior, 0, l_rtsLayer)
                        if (jexc != 0) {
    break
    }
                        break
                    }
                }
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func WorkWaypoint__m_getType_0(this int64) int64 {
        return 2
    return 0
    return 0
}

