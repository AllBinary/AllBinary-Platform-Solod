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

// jclass Waypoint extends WaypointBase implements BuildingEventListenerInterface
// jfield Waypoint logUtil basicArrayListUtil ownerLayer endList paths
var Waypoint__sinit int64 = 0
func Waypoint__clinit() int64 {
    if (Waypoint__sinit != 0) {
        return 0
    }
    Waypoint__sinit = 1
    WaypointBase__clinit()
    return 0
    return 0
}
func Waypoint__initFields(this int64) int64 {
    Waypoint__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint__uset_endList(this, jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this)))
    if (jexc != 0) {
        return 0
    }
    Waypoint__uset_paths(this, jgetf_NULL_ARRAY_OF_ARRAY(Waypoint__uget_basicArrayListUtil(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Waypoint__init_2(this int64, p_ownerLayer int64, p_sound int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_sound int64 = p_sound
    _ = l_sound
        WaypointBase__init_1(this, l_sound)
        if (jexc != 0) {
    return 0
    }
        Waypoint__initFields(this)
        Waypoint__uset_ownerLayer(this, l_ownerLayer)
    return 0
    return 0
}
func Waypoint__new_2(p_ownerLayer int64, p_sound int64) int64 {
    Waypoint__clinit()
    var this int64 = jnew(jcid_Waypoint, jsize_Waypoint)
    _ = this
    Waypoint__init_2(this, p_ownerLayer, p_sound)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Waypoint__m_setAllBinaryGameLayerManager_1__pO(this int64, p_allBinaryGameLayerManager int64) int64 {
    var l_allBinaryGameLayerManager int64 = p_allBinaryGameLayerManager
    _ = l_allBinaryGameLayerManager
        WaypointBase__m_setAllBinaryGameLayerManager_1__hO__xAllBinaryGameLayerManager(this, l_allBinaryGameLayerManager)
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCompositeInterface int64 = l_allBinaryGameLayerManager
        _ = l_geographicMapCompositeInterface
        var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
        _ = l_geographicMapInterface
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        if jt(jb(Waypoint__uget_paths(this) != jgetf_NULL_ARRAY_OF_ARRAY(Waypoint__uget_basicArrayListUtil(this)))) {
            jthrow(RuntimeException__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        Waypoint__uset_endList(this, jm_getEndGeographicMapCellPositionList_0(Waypoint__uget_ownerLayer(this)))
        if (jexc != 0) {
    return 0
    }
        Waypoint__uset_paths(this, jr_newArray2(jm_getColumns_0(l_tiledLayer), jm_getRows_0(l_tiledLayer)))
        if (jexc != 0) {
    return 0
    }
        jm_clearPaths_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_releaseCachedPaths_0(this int64) int64 {
        {
            var l_columnIndex int64 = jr_alen(Waypoint__uget_paths(this))
        _ = l_columnIndex
            var jfirst_N80662 bool = true
_ = jfirst_N80662
            for {
                jfirst_N80662 = false
                if (!jt(jb(jr_predec(&l_columnIndex) >= 0))) {
                    break
                }
            {
                var l_rowIndex int64 = jr_alen(Waypoint__uget_paths(this))
            _ = l_rowIndex
                var jfirst_N80670 bool = true
_ = jfirst_N80670
                for {
                    jfirst_N80670 = false
                    if (!jt(jb(jr_predec(&l_rowIndex) >= 0))) {
                        break
                    }
                var l_pathsList int64 = jr_aget(jr_aget(Waypoint__uget_paths(this), l_columnIndex), l_rowIndex)
                _ = l_pathsList
                if (jexc != 0) {
    break
    }
                if jt(jb(l_pathsList != jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this)))) {
                    jm_release_1__hO__xBasicArrayList(BasicGeographicMapExtractedPathsCacheFactory__s_getInstance_0(), l_pathsList)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_getPathsListFromCacheOnly_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        return jr_aget(jr_aget(Waypoint__uget_paths(this), jm_getColumn_0(l_geographicMapCellPosition)), jm_getRow_0(l_geographicMapCellPosition))
    return 0
    return 0
}
func Waypoint__m_getPathsListRunnable_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_pathsList int64 = jr_aget(jr_aget(Waypoint__uget_paths(this), jm_getColumn_0(l_geographicMapCellPosition)), jm_getRow_0(l_geographicMapCellPosition))
        _ = l_pathsList
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_pathsList == jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this)))) {
            l_pathsList = jm_createPaths_1__hO__xGeographicMapCellPosition(this, l_geographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
            jr_aset(jr_aget(Waypoint__uget_paths(this), jm_getColumn_0(l_geographicMapCellPosition)), jm_getRow_0(l_geographicMapCellPosition), l_pathsList)
            if (jexc != 0) {
    return 0
    }
        }
        return l_pathsList
    return 0
    return 0
}
func Waypoint__m_getEndGeographicMapCellPosition_1__pO(this int64, p_startGeographicMapCellPosition int64) int64 {
    var l_startGeographicMapCellPosition int64 = p_startGeographicMapCellPosition
    _ = l_startGeographicMapCellPosition
        var l_endGeographicMapCellPosition int64 = jm_getRandom_1__hO(Waypoint__uget_basicArrayListUtil(this), Waypoint__uget_endList(this))
        _ = l_endGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_startGeographicMapCellPosition == l_endGeographicMapCellPosition)) {
            {
                var l_index int64 = ji(jm_size_0(Waypoint__uget_endList(this)) - 1)
            _ = l_index
                var jfirst_N81540 bool = true
_ = jfirst_N81540
                for {
                    if (!jfirst_N81540) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N81540 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                l_endGeographicMapCellPosition = jm_get_1__hI(Waypoint__uget_endList(this), l_index)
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
func Waypoint__m_createPaths_1__pO(this int64, p_startGeographicMapCellPosition int64) int64 {
    var l_startGeographicMapCellPosition int64 = p_startGeographicMapCellPosition
    _ = l_startGeographicMapCellPosition
        if jt(jb(jm_size_0(Waypoint__uget_endList(this)) == 0)) {
            return jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this))
        }
        var l_endGeographicMapCellPosition int64 = jm_getEndGeographicMapCellPosition_1__hO__xGeographicMapCellPosition(this, l_startGeographicMapCellPosition)
        _ = l_endGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_endGeographicMapCellPosition == 0)) {
            return jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this))
        }
        if jt(jb(l_startGeographicMapCellPosition == l_endGeographicMapCellPosition)) {
            if jt(jm_shouldHandleStartSameAsEnd_0(Waypoint__uget_ownerLayer(this))) {
                return jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this))
            } else {
                jthrow(Exception__new_1(jr_concat(jr_literal(&jls_75f0ccdeb079, "Start should not be End: "), jr_strOfLong(jm_size_0(Waypoint__uget_endList(this))))))
                if (jexc != 0) {
    return 0
    }
            }
        }
        var l_geographicMapCompositeInterface int64 = Waypoint__uget_allBinaryGameLayerManagerP(this)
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
        var l_list int64 = jm_getInstanceNoCache_3__hOOI__xBasicGeographicMap_PathFindingInfo_int(PathGenerator__s_getInstance_0(), l_geographicMapInterface, l_pathFindingInfo, 2)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(l_list) < 1)) {
            jthrow(Exception__new_1(jr_literal(&jls_4fa620385f58, "Path may have been cleared by clearing caching")))
            if (jexc != 0) {
    return 0
    }
        }
        return l_list
    return 0
    return 0
}
func Waypoint__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_onBuildingEvent_1__pO(this int64, p_event int64) int64 {
    var l_event int64 = p_event
    _ = l_event
        jm_clearPaths_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_clearPaths_0(this int64) int64 {
        {
            var l_columnIndex int64 = jr_alen(Waypoint__uget_paths(this))
        _ = l_columnIndex
            var jfirst_N83161 bool = true
_ = jfirst_N83161
            for {
                jfirst_N83161 = false
                if (!jt(jb(jr_predec(&l_columnIndex) >= 0))) {
                    break
                }
            {
                var l_rowIndex int64 = jr_alen(Waypoint__uget_paths(this))
            _ = l_rowIndex
                var jfirst_N83169 bool = true
_ = jfirst_N83169
                for {
                    jfirst_N83169 = false
                    if (!jt(jb(jr_predec(&l_rowIndex) >= 0))) {
                        break
                    }
                jr_aset(jr_aget(Waypoint__uget_paths(this), l_columnIndex), l_rowIndex, jm_getImmutableInstance_0(Waypoint__uget_basicArrayListUtil(this)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_reset_0(this int64) int64 {
        jm_clear_0(jm_getConnectedWaypointList_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_releaseCachedPaths_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint__m_visit_1__pO(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
        if jt(jb(jr_aget(jm_getGroupInterface_0(l_unitLayer), 0) != jr_aget(jm_getGroupInterface_0(Waypoint__uget_ownerLayer(this)), 0))) {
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
                    jm_handleCost_1__hO(l_unitLayer, Waypoint__uget_ownerLayer(this))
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
var jls_4fa620385f58 int64 = 0

