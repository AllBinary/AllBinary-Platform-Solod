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

// jclass MultipassNoCacheWaypoint extends WaypointBase implements BuildingEventListenerInterface
// jfield MultipassNoCacheWaypoint logUtil ownerLayer
var MultipassNoCacheWaypoint__sinit int64 = 0
func MultipassNoCacheWaypoint__clinit() int64 {
    if (MultipassNoCacheWaypoint__sinit != 0) {
        return 0
    }
    MultipassNoCacheWaypoint__sinit = 1
    WaypointBase__clinit()
    return 0
    return 0
}
func MultipassNoCacheWaypoint__initFields(this int64) int64 {
    MultipassNoCacheWaypoint__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MultipassNoCacheWaypoint__init_2(this int64, p_ownerLayer int64, p_sound int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_sound int64 = p_sound
    _ = l_sound
        WaypointBase__init_1(this, l_sound)
        if (jexc != 0) {
    return 0
    }
        MultipassNoCacheWaypoint__initFields(this)
        MultipassNoCacheWaypoint__uset_ownerLayer(this, l_ownerLayer)
    return 0
    return 0
}
func MultipassNoCacheWaypoint__new_2(p_ownerLayer int64, p_sound int64) int64 {
    MultipassNoCacheWaypoint__clinit()
    var this int64 = jnew(jcid_MultipassNoCacheWaypoint, jsize_MultipassNoCacheWaypoint)
    _ = this
    MultipassNoCacheWaypoint__init_2(this, p_ownerLayer, p_sound)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultipassNoCacheWaypoint__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        WaypointBase__m_setAllBinaryGameLayerManager_1__hO__xAllBinaryGameLayerManager(this, l_allBinaryGameLayerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_releaseCachedPaths_0(this int64) int64 {
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_getPathFindingInfo_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_startGeographicMapCellPosition int64 = l_geographicMapCellPosition
        _ = l_startGeographicMapCellPosition
        var l_endGeographicMapCellPosition int64 = jm_getEndGeographicMapCellPosition_1__hO__xGeographicMapCellPosition(this, l_startGeographicMapCellPosition)
        _ = l_endGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_endGeographicMapCellPosition == 0)) {
            return PathFindingInfo__sget_NULL_PATH_FINDING_INFO()
        }
        if jt(jb(l_startGeographicMapCellPosition == l_endGeographicMapCellPosition)) {
            if jt(jm_shouldHandleStartSameAsEnd_0(MultipassNoCacheWaypoint__uget_ownerLayer(this))) {
                return PathFindingInfo__sget_NULL_PATH_FINDING_INFO()
            } else {
                jthrow(Exception__new_1(jr_concat(jr_literal(&jls_75f0ccdeb079, "Start should not be End: "), jr_strOf(l_endGeographicMapCellPosition))))
                if (jexc != 0) {
    return 0
    }
            }
        }
        var l_geographicMapCompositeInterface int64 = MultipassNoCacheWaypoint__uget_allBinaryGameLayerManagerP(this)
        _ = l_geographicMapCompositeInterface
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        var l_raceTrackGeographicMap int64 = l_geographicMapInterface
        _ = l_raceTrackGeographicMap
        var l_raceTrackGeographicMapCellTypeFactory int64 = jm_getGeographicMapCellTypeFactory_0(l_raceTrackGeographicMap)
        _ = l_raceTrackGeographicMapCellTypeFactory
        if (jexc != 0) {
    return 0
    }
        var l_customMapGenerator int64 = jm_getCustomMapGenerator_0(l_raceTrackGeographicMap)
        _ = l_customMapGenerator
        if (jexc != 0) {
    return 0
    }
        jm_copyMapIntoCustomMap_0(l_customMapGenerator)
        if (jexc != 0) {
    return 0
    }
        var l_customMapArray int64 = jm_getCustomMapArray_0(l_customMapGenerator)
        _ = l_customMapArray
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_customMapArray, jm_getRow_0(l_startGeographicMapCellPosition)), jm_getColumn_0(l_startGeographicMapCellPosition), jm_getStartType_0(l_raceTrackGeographicMapCellTypeFactory))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_customMapArray, jm_getRow_0(l_endGeographicMapCellPosition)), jm_getColumn_0(l_endGeographicMapCellPosition), jm_getEndType_0(l_raceTrackGeographicMapCellTypeFactory))
        if (jexc != 0) {
    return 0
    }
        var l_pathFindingInfo int64 = jm_getInstancePathFindingInfo_2__hOA(PathFindingInfoFactory__s_getInstance_0(), l_raceTrackGeographicMap, l_customMapArray)
        _ = l_pathFindingInfo
        if (jexc != 0) {
    return 0
    }
        return l_pathFindingInfo
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_getPathsList_3__pOOO(this int64, p_geographicMapCellPosition int64, p_pathFindingInfo int64, p_multipassState int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_multipassState int64 = p_multipassState
    _ = l_multipassState
        for {
            if jt(jb(l_pathFindingInfo == 0)) {
                jm_putF_3__hSOS(MultipassNoCacheWaypoint__uget_logUtil(this), jr_concat(jr_literal(&jls_319b89ebb83c, "pathFindingInfo: "), jr_strOf(l_pathFindingInfo)), this, jr_literal(&jls_57c921e47d6e, "getPathsList"))
                if (jexc != 0) {
    break
    }
                return jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0())
            }
            var l_geographicMapCompositeInterface int64 = MultipassNoCacheWaypoint__uget_allBinaryGameLayerManagerP(this)
            _ = l_geographicMapCompositeInterface
            var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
            _ = l_geographicMapInterface
            if (jexc != 0) {
    break
    }
            var l_list int64 = jm_createN_4__hOOIO__xBasicGeographicMap_PathFindingInfo_int_MultipassState(PathGenerator__s_getInstance_0(), l_geographicMapInterface, l_pathFindingInfo, 2, l_multipassState)
            _ = l_list
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jb(l_list != 0)) && jt(jb(l_list != jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))))) {
                if jt(jb(jm_size_0(l_list) < 1)) {
                    jthrow(Exception__new_1(jr_literal(&jls_4fa620385f58, "Path may have been cleared by clearing caching")))
                    if (jexc != 0) {
    break
    }
                }
                return l_list
            }
            return jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0())
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(MultipassNoCacheWaypoint__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_57c921e47d6e, "getPathsList"), l_e)
            if (jexc != 0) {
    return 0
    }
            return jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0())
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_getEndGeographicMapCellPosition_1__pO(this int64, p_startGeographicMapCellPosition int64) int64 {
    var l_startGeographicMapCellPosition int64 = p_startGeographicMapCellPosition
    _ = l_startGeographicMapCellPosition
        var l_endList int64 = jm_getEndGeographicMapCellPositionList_0(MultipassNoCacheWaypoint__uget_ownerLayer(this))
        _ = l_endList
        if (jexc != 0) {
    return 0
    }
        var l_endGeographicMapCellPosition int64 = jm_getRandom_1__hO__xBasicArrayList(BasicArrayListUtil__s_getInstance_0(), l_endList)
        _ = l_endGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_startGeographicMapCellPosition == l_endGeographicMapCellPosition)) {
            {
                var l_index int64 = ji(jm_size_0(l_endList) - 1)
            _ = l_index
                var jfirst_N82012 bool = true
_ = jfirst_N82012
                for {
                    if (!jfirst_N82012) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N82012 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                l_endGeographicMapCellPosition = jm_get_1__hI(l_endList, l_index)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_startGeographicMapCellPosition != l_endGeographicMapCellPosition)) {
                    break
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        return l_endGeographicMapCellPosition
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_onBuildingEvent_1__pO(this int64, p_event int64) int64 {
    var l_event int64 = p_event
    _ = l_event
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_reset_0(this int64) int64 {
        jm_clear_0(jm_getConnectedWaypointList_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MultipassNoCacheWaypoint__m_visit_1__pO(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
        if jt(jb(jr_aget(jm_getGroupInterface_0(l_unitLayer), 0) != jr_aget(jm_getGroupInterface_0(MultipassNoCacheWaypoint__uget_ownerLayer(this)), 0))) {
            return 0
        }
        var l_size int64 = jm_size_0(jm_getConnectedWaypointList_0(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_size > 0)) {
            var l_unitWaypointBehavior int64 = jm_getWaypointBehavior_0(l_unitLayer)
            _ = l_unitWaypointBehavior
            if (jexc != 0) {
    return 0
    }
            for jt(jb(jm_size_0(jm_getConnectedWaypointList_0(this)) > 0)) {
                var l_rtsLayer int64 = jm_get_1__hI(jm_getConnectedWaypointList_0(this), 0)
                _ = l_rtsLayer
                if (jexc != 0) {
    break
    }
                if jt(jm_isDestroyed_0(l_rtsLayer)) {
                    jm_remove_1__hO__xCollidableDestroyableDamageableLayer(jm_getConnectedWaypointList_0(this), l_rtsLayer)
                    if (jexc != 0) {
    break
    }
                } else {
                    jm_handleCost_1__hO(l_unitLayer, MultipassNoCacheWaypoint__uget_ownerLayer(this))
                    if (jexc != 0) {
    break
    }
                    jm_insertWaypoint_2__hIO__xint_CollidableDestroyableDamageableLayer(l_unitWaypointBehavior, 0, l_rtsLayer)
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
    return 0
    return 0
}
var jls_75f0ccdeb079 int64 = 0
var jls_319b89ebb83c int64 = 0
var jls_57c921e47d6e int64 = 0
var jls_4fa620385f58 int64 = 0

