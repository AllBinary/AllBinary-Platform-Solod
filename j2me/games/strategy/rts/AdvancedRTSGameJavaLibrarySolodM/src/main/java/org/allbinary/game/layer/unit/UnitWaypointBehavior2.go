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
// jpackage org.allbinary.game.layer.unit

// jclass UnitWaypointBehavior2 extends UnitWaypointBehavior
// jfield UnitWaypointBehavior2 logUtil unitWaypointStrings basicColorFactory layerDistanceUtil pathFindingThreadPool progressTimeDelayHelper wanderPathsList waypointPathRunnable sensorRange closeRange nextUnvisitedPathGeographicMapCellPosition afterNextUnvisitedPathGeographicMapCellPosition waitingOnTargetPath waitingOnWaypointPath targetWithoutCachedPathLayerInterface buildingSteeringVisitor
var UnitWaypointBehavior2__sinit int64 = 0
var UnitWaypointBehavior2__sv_runningWaypointPathList int64 = 0
func UnitWaypointBehavior2__sget_runningWaypointPathList() int64 {
    UnitWaypointBehavior2__clinit()
    return UnitWaypointBehavior2__sv_runningWaypointPathList
    return 0
}
func UnitWaypointBehavior2__sset_runningWaypointPathList(v int64) int64 {
    UnitWaypointBehavior2__clinit()
    UnitWaypointBehavior2__sv_runningWaypointPathList = v
    return v
    return 0
}
var UnitWaypointBehavior2__sv_TARGET_DISTANCE int64 = 0
func UnitWaypointBehavior2__sget_TARGET_DISTANCE() int64 {
    UnitWaypointBehavior2__clinit()
    return UnitWaypointBehavior2__sv_TARGET_DISTANCE
    return 0
}
func UnitWaypointBehavior2__sset_TARGET_DISTANCE(v int64) int64 {
    UnitWaypointBehavior2__clinit()
    UnitWaypointBehavior2__sv_TARGET_DISTANCE = v
    return v
    return 0
}
var UnitWaypointBehavior2__sv_TARGET_LAYER int64 = 0
func UnitWaypointBehavior2__sget_TARGET_LAYER() int64 {
    UnitWaypointBehavior2__clinit()
    return UnitWaypointBehavior2__sv_TARGET_LAYER
    return 0
}
func UnitWaypointBehavior2__sset_TARGET_LAYER(v int64) int64 {
    UnitWaypointBehavior2__clinit()
    UnitWaypointBehavior2__sv_TARGET_LAYER = v
    return v
    return 0
}
func UnitWaypointBehavior2__clinit() int64 {
    if (UnitWaypointBehavior2__sinit != 0) {
        return 0
    }
    UnitWaypointBehavior2__sinit = 1
    UnitWaypointBehavior__clinit()
    UnitWaypointBehavior2__sv_runningWaypointPathList = BasicArrayListD__new_0()
    UnitWaypointBehavior2__sv_TARGET_DISTANCE = jr_literal(&jls_da40ac954388, "Target Distance")
    UnitWaypointBehavior2__sv_TARGET_LAYER = jr_literal(&jls_433817da9d81, "Target Layer")
    return 0
    return 0
}
func UnitWaypointBehavior2__initFields(this int64) int64 {
    UnitWaypointBehavior2__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_unitWaypointStrings(this, UnitWaypointStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_basicColorFactory(this, BasicColorFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_layerDistanceUtil(this, LayerDistanceUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_pathFindingThreadPool(this, PathFindingThreadPool__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_sensorRange(this, 0)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_closeRange(this, 0)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_nextUnvisitedPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_afterNextUnvisitedPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_targetWithoutCachedPathLayerInterface(this, CollidableDestroyableDamageableLayer__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior2__uset_buildingSteeringVisitor(this, BuildingSteeringVisitor__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__init_2(this int64, p_ownerAdvancedRTSGameLayer int64, p_fakeWaypoint int64) int64 {
    var l_ownerAdvancedRTSGameLayer int64 = p_ownerAdvancedRTSGameLayer
    _ = l_ownerAdvancedRTSGameLayer
    var l_fakeWaypoint int64 = p_fakeWaypoint
    _ = l_fakeWaypoint
        UnitWaypointBehavior__init_2(this, l_ownerAdvancedRTSGameLayer, l_fakeWaypoint)
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__initFields(this)
        UnitWaypointBehavior2__uset_progressTimeDelayHelper(this, TimeDelayHelper__new_1(5000))
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__uset_wanderPathsList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var jif_N82244 int64 = 0
    if jt(J2MEUtil__s_isHTML_0()) {
    jif_N82244 = MultipassWaypointPathRunnable__new_0()
    } else {
    jif_N82244 = WaypointPathRunnable__new_0()
    }
    UnitWaypointBehavior2__uset_waypointPathRunnable(this, jif_N82244)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__new_2(p_ownerAdvancedRTSGameLayer int64, p_fakeWaypoint int64) int64 {
    UnitWaypointBehavior2__clinit()
    var this int64 = jnew(jcid_UnitWaypointBehavior2, jsize_UnitWaypointBehavior2)
    _ = this
    UnitWaypointBehavior2__init_2(this, p_ownerAdvancedRTSGameLayer, p_fakeWaypoint)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UnitWaypointBehavior2__m_initRange_1__pI(this int64, p_weaponRange int64) int64 {
    var l_weaponRange int64 = p_weaponRange
    _ = l_weaponRange
        UnitWaypointBehavior__m_initRange_1__hI(this, l_weaponRange)
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__uset_closeRange(this, l_weaponRange)
        UnitWaypointBehavior2__uset_sensorRange(this, ji(l_weaponRange * 4))
        jm_initRange_3__hUII(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), UnitWaypointBehavior2__uget_closeRange(this), UnitWaypointBehavior2__uget_sensorRange(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_getNextUnvisitedPathGeographicMapCellPosition_0(this int64) int64 {
        return UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this)
    return 0
    return 0
}
func UnitWaypointBehavior2__m_isRunning_0(this int64) int64 {
        if jt(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_processTick_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        if jt(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this))) {
            if jt(jb(UnitWaypointBehavior2__uget_waypointPathsListP(this) != UnitWaypointBehavior2__sget_runningWaypointPathList())) {
                jm_setRunning_1__hZ(UnitWaypointBehavior2__uget_waypointPathRunnable(this), 0)
                if (jexc != 0) {
    return 0
    }
                if jt(UnitWaypointBehavior2__uget_waitingOnTargetPath(this)) {
                    jm_setTargetPath_0(this)
                    if (jexc != 0) {
    return 0
    }
                } else if jt(UnitWaypointBehavior2__uget_waitingOnWaypointPath(this)) {
                    jm_setWaypointPath_1__hO__xAdvancedRTSGameLayer(this, jm_getTargetLayer_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this)))
                    if (jexc != 0) {
    return 0
    }
                } else {
                    jthrow(Exception__new_1(jr_literal(&jls_40b7693b65f9, "Should not happen")))
                    if (jexc != 0) {
    return 0
    }
                }
            } else {
                return 0
            }
        }
        jm_processTargetList_0(this)
        if (jexc != 0) {
    return 0
    }
        if jt(jnot(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this)))) {
            jm_processWaypoint_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            return 0
        }
        if jt(jnot(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this)))) {
            jm_processTargeting_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            return 0
        }
        if jt(jnot(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this)))) {
            jm_teleportIfNoProgress_0(this)
            if (jexc != 0) {
    return 0
    }
        } else {
            return 0
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_onEnemyMovement_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_anotherTargetDistance int64 = jm_getDistance_2__hUO(UnitWaypointBehavior2__uget_layerDistanceUtil(this), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_layerInterface)
        _ = l_anotherTargetDistance
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_layerInterface == UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))) {
            jm_setCurrentTargetDistance_1__hI(this, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_processPossibleTarget_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_processPossibleTarget_2__pOI(this int64, p_layerInterface int64, p_anotherTargetDistance int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
        var l_isShorterThanCurrentTargetDistance int64 = jb(jm_getCurrentTargetDistance_0(this) > l_anotherTargetDistance)
        _ = l_isShorterThanCurrentTargetDistance
        if (jexc != 0) {
    return 0
    }
        var l_isCurrentTargetDestroyed int64 = jb(jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) && jt(jm_isDestroyed_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))))
        _ = l_isCurrentTargetDestroyed
        if (jexc != 0) {
    return 0
    }
        jm_processPossibleTarget_6__hUOOIZZ(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_layerInterface, l_anotherTargetDistance, l_isShorterThanCurrentTargetDistance, l_isCurrentTargetDestroyed)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jm_isWaypointListEmptyOrOnlyTargets_0(this)) && jt(jm_isInSensorRange_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance)))) && jt((jb(jt(l_isShorterThanCurrentTargetDistance) || jt(l_isCurrentTargetDestroyed)))))) {
            jm_processSetTarget_4__hUOOI(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_layerInterface, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
            jm_setTarget_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(jt(jm_isCloseRange_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance)) && jt((jb(jt(l_isShorterThanCurrentTargetDistance) || jt(l_isCurrentTargetDestroyed)))))) {
            jm_processPossibleTargetCloser_4__hUOOI(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_layerInterface, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
            jm_setTarget_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_teleportIfNoProgress_0(this int64) int64 {
        if jt(jb(jt(jm_isTrackingWaypoint_0(this)) || jt(jm_isDestroyed_0(jm_getParentLayer_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))))) {
            if jt(jb(jt(jm_isTimeTNT_0(UnitWaypointBehavior2__uget_progressTimeDelayHelper(this))) && jt(jb(UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this) != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())))) {
                jm_teleportTo_1__hO(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this))
                if (jexc != 0) {
    return 0
    }
            }
            if jt(jm_isTimeTNT_0(jm_getCompleteTimeDelayHelper_0(this))) {
                var l_geographicMapCellPosition int64 = jm_get_1__hI(jm_getTracked_0(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this)), ji(jm_getSize_0(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this)) - 1))
                _ = l_geographicMapCellPosition
                if (jexc != 0) {
    return 0
    }
                jm_teleportTo_1__hO__xGeographicMapCellPosition(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_geographicMapCellPosition)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_setTarget_2__pOI(this int64, p_layerInterface int64, p_anotherTargetDistance int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
        jm_setTarget_4__hUOOI(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_layerInterface, l_anotherTargetDistance)
        if (jexc != 0) {
    return 0
    }
        jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_TARGET(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_GREEN(BasicColorFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_setLoad_1__hI(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), 0)
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentTargetDistance_1__hI(this, l_anotherTargetDistance)
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentTargetLayerInterface_1__hO__xAdvancedRTSGameLayer(this, l_layerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_setTrackingWaypoint_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(UnitWaypointBehavior2__uget_targetList(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jnot(jm_isCloseRange_2__hOI__xAdvancedRTSGameLayer_int(this, l_layerInterface, l_anotherTargetDistance))) && jt(jm_canInsertWaypoint_2__hIU(this, 0, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))))) {
            var l_geographicMapCellPosition int64 = jm_getCurrentGeographicMapCellPosition_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
            _ = l_geographicMapCellPosition
            if (jexc != 0) {
    return 0
    }
            var l_pathFindingLayerInterface int64 = (UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))
            _ = l_pathFindingLayerInterface
            var l_waypoint int64 = jm_getWaypoint_0(jm_getWaypointBehavior_0(l_pathFindingLayerInterface))
            _ = l_waypoint
            if (jexc != 0) {
    return 0
    }
            var l_list int64 = jm_getPathsListFromCacheOnly_1__hO__xGeographicMapCellPosition(l_waypoint, l_geographicMapCellPosition)
            _ = l_list
            if (jexc != 0) {
    return 0
    }
            jm_setWaypointPathsList_1__hO__xBasicArrayList(this, l_list)
            if (jexc != 0) {
    return 0
    }
            if jt(jb(UnitWaypointBehavior2__uget_waypointPathsListP(this) == 0)) {
                UnitWaypointBehavior2__uset_targetWithoutCachedPathLayerInterface(this, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))
            } else if jt(jb(jm_size_0(UnitWaypointBehavior2__uget_waypointPathsListP(this)) != 0)) {
                jm_setTargetPath_0(this)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_setTargetPath_0(this int64) int64 {
        if jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            if jt(jm_isDestroyed_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))) {
                jm_setTargetPath_1__hU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
                if (jexc != 0) {
    return 0
    }
                jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_KILL(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_ORANGE(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                if (jexc != 0) {
    return 0
    }
                jm_clearTarget_0(this)
                if (jexc != 0) {
    return 0
    }
                return 0
            }
            if jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) == jm_getTargetLayer_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this)))) {
                jm_setTargetPathIgnoreNewPath_2__hUO(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this)
                if (jexc != 0) {
    return 0
    }
                jm_insertWaypoint_2__hIU(this, 0, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))
                if (jexc != 0) {
    return 0
    }
                jm_setRandomGeographicMapCellHistory_1__hU(this, UnitWaypointBehavior2__uget_waypointPathsListP(this))
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_setGeographicMapCellHistoryPath_1__pO(this int64, p_geographicMapCellPositionBasicArrayList int64) int64 {
    var l_geographicMapCellPositionBasicArrayList int64 = p_geographicMapCellPositionBasicArrayList
    _ = l_geographicMapCellPositionBasicArrayList
        jm_setCurrentPathGeographicMapCellPosition_1__hU(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__uset_nextUnvisitedPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
        UnitWaypointBehavior__m_setGeographicMapCellHistoryPath_1__hO__xBasicArrayList(this, l_geographicMapCellPositionBasicArrayList)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_processWaypoint_0(this int64) int64 {
        var l_size int64 = jm_size_0(UnitWaypointBehavior2__uget_targetList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_size > 0)) {
            var l_targetLayer int64 = jm_get_1__hI(UnitWaypointBehavior2__uget_targetList(this), 0)
            _ = l_targetLayer
            if (jexc != 0) {
    return 0
    }
            jm_processWaypoint_4__hUOOI(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_targetLayer, l_size)
            if (jexc != 0) {
    return 0
    }
            if jt(jm_isDestroyed_0(l_targetLayer)) {
                jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_WAYPOINT_DESTROYED_SHORT(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_YELLOW(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                if (jexc != 0) {
    return 0
    }
                jm_removeWaypoint_2__hOS__xAdvancedRTSGameLayer_String(this, l_targetLayer, jgetf_WAYPOINT_DESTROYED(UnitWaypointBehavior2__uget_unitWaypointStrings(this)))
                if (jexc != 0) {
    return 0
    }
            } else {
                var l_geographicMapCellPosition int64 = jm_getCurrentGeographicMapCellPosition_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
                _ = l_geographicMapCellPosition
                if (jexc != 0) {
    return 0
    }
                if jt(jm_isTrackingWaypoint_0(this)) {
                    jm_processWaypointTracked_2__hUO(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this)
                    if (jexc != 0) {
    return 0
    }
                    if jt(jm_visitIfAtMidPoint_1__hO__xGeographicMapCellPosition(this, l_geographicMapCellPosition)) {
                        jm_processWaypointTrackedVisit_2__hUO(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_geographicMapCellPosition)
                        if (jexc != 0) {
    return 0
    }
                    }
                    if jt(jb(jt(jm_isAllVisited2_0(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this))) && jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())))) {
                        var l_oldWaypointLayer int64 = UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)
                        _ = l_oldWaypointLayer
                        jm_visit_1__hU(jm_getWaypoint_0(jm_getWaypointBehavior_0(l_oldWaypointLayer)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
                        if (jexc != 0) {
    return 0
    }
                        jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_ALL_VISITED_SHORT(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_GREEN(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                        if (jexc != 0) {
    return 0
    }
                        jm_removeWaypoint_2__hOS__xAdvancedRTSGameLayer_String(this, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this), jgetf_ALL_VISITED(UnitWaypointBehavior2__uget_unitWaypointStrings(this)))
                        if (jexc != 0) {
    return 0
    }
                    }
                } else if jt(jb(jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) == 0)) || jt(UnitWaypointBehavior2__uget_waypointOverridesAttacking(this)))) {
                    var l_list int64 = jm_getPathsListFromCacheOnly_1__hO__xGeographicMapCellPosition(jm_getWaypoint_0(jm_getWaypointBehavior_0(l_targetLayer)), l_geographicMapCellPosition)
                    _ = l_list
                    if (jexc != 0) {
    return 0
    }
                    jm_setWaypointPathsList_1__hO__xBasicArrayList(this, l_list)
                    if (jexc != 0) {
    return 0
    }
                    if jt(jb(UnitWaypointBehavior2__uget_waypointPathsListP(this) == 0)) {
                        UnitWaypointBehavior2__uset_waitingOnWaypointPath(this, 1)
                        jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_THINKING(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_GREEN(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                        if (jexc != 0) {
    return 0
    }
                        jm_runWaypointPathTask_1__hO__xAdvancedRTSGameLayer(this, l_targetLayer)
                        if (jexc != 0) {
    return 0
    }
                        return 0
                    }
                    jm_setWaypointPath_1__hO__xAdvancedRTSGameLayer(this, l_targetLayer)
                    if (jexc != 0) {
    return 0
    }
                }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_wander_0(this int64) int64 {
        if jt(jm_isAllVisited2_0(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this))) {
            jm_wander_1__hU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
            if (jexc != 0) {
    return 0
    }
            jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_WANDERING(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_RED(UnitWaypointBehavior2__uget_basicColorFactory(this)))
            if (jexc != 0) {
    return 0
    }
            jm_clear_0(UnitWaypointBehavior2__uget_wanderPathsList(this))
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hU(UnitWaypointBehavior2__uget_wanderPathsList(this), jm_getSurroundingGeographicMapCellPositionList_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))
            if (jexc != 0) {
    return 0
    }
            jm_setRandomGeographicMapCellHistory_1__hO(this, UnitWaypointBehavior2__uget_wanderPathsList(this))
            if (jexc != 0) {
    return 0
    }
        }
        jm_visitIfAtMidPoint_1__hU(this, jm_getCurrentPathGeographicMapCellPosition_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_updateCurrentPathGeographicMapCellPosition_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_trackTo_1__hS(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), jgetf_NEXT_PATH_NODE(UnitWaypointBehavior2__uget_unitWaypointStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_visitIfAtMidPoint_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_unitLayer int64 = UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)
        _ = l_unitLayer
        if jt(jb(jt(jb(l_geographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jb(UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this) == l_geographicMapCellPosition)))) {
            var l_point int64 = jm_getMidPoint_0(l_geographicMapCellPosition)
            _ = l_point
            if (jexc != 0) {
    return 0
    }
            var l_afterNextPoint int64 = jm_getMidPoint_0(UnitWaypointBehavior2__uget_afterNextUnvisitedPathGeographicMapCellPosition(this))
            _ = l_afterNextPoint
            if (jexc != 0) {
    return 0
    }
            var l_beyondMidPoint int64 = 1
            _ = l_beyondMidPoint
            if jt(jb(jm_getColumn_0(l_geographicMapCellPosition) == jm_getColumn_0(UnitWaypointBehavior2__uget_afterNextUnvisitedPathGeographicMapCellPosition(this)))) {
            } else if jt(jb(jm_getX_0(l_point) < jm_getX_0(l_afterNextPoint))) {
                if jt(jb(ji(jm_getXP_0(l_unitLayer) + jm_getHalfWidth_0(l_unitLayer)) < jm_getX_0(l_point))) {
                    l_beyondMidPoint = 0
                }
            } else {
                if jt(jb(ji(jm_getXP_0(l_unitLayer) + jm_getHalfWidth_0(l_unitLayer)) > jm_getX_0(l_point))) {
                    l_beyondMidPoint = 0
                }
            }
            if jt(jb(jm_getRow_0(l_geographicMapCellPosition) == jm_getRow_0(UnitWaypointBehavior2__uget_afterNextUnvisitedPathGeographicMapCellPosition(this)))) {
            } else if jt(jb(jm_getY_0(l_point) < jm_getY_0(l_afterNextPoint))) {
                if jt(jb(ji(jm_getYP_0(l_unitLayer) + jm_getHalfHeight_0(l_unitLayer)) < jm_getY_0(l_point))) {
                    l_beyondMidPoint = 0
                }
            } else {
                if jt(jb(ji(jm_getYP_0(l_unitLayer) + jm_getHalfHeight_0(l_unitLayer)) > jm_getY_0(l_point))) {
                    l_beyondMidPoint = 0
                }
            }
            if jt(l_beyondMidPoint) {
                return jm_visit_1__hO__xGeographicMapCellPosition(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this), l_geographicMapCellPosition)
            }
        }
        return 0
    return 0
    return 0
}
func UnitWaypointBehavior2__m_processTargetList_0(this int64) int64 {
        UnitWaypointBehavior2__uset_targetWithoutCachedPathLayerInterface(this, CollidableDestroyableDamageableLayer__s_getNullInstance_0())
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(jm_getPossibleTargetList_0(this)) - 1)
        _ = l_index
            var jfirst_N88514 bool = true
_ = jfirst_N88514
            for {
                if (!jfirst_N88514) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N88514 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_layerInterface int64 = jm_get_1__hI(jm_getPossibleTargetList_0(this), l_index)
            _ = l_layerInterface
            if (jexc != 0) {
    break
    }
            if jt(jm_isDestroyed_0(l_layerInterface)) {
                jm_remove_1__hO__xAdvancedRTSGameLayer(jm_getPossibleTargetList_0(this), l_layerInterface)
                if (jexc != 0) {
    break
    }
            } else {
                jm_onEnemyMovement_1__hO__xAdvancedRTSGameLayer(this, l_layerInterface)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(UnitWaypointBehavior2__uget_targetWithoutCachedPathLayerInterface(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            UnitWaypointBehavior2__uset_waitingOnTargetPath(this, 1)
            jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_THINKING_ABOUT_TARGET(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_GREEN(UnitWaypointBehavior2__uget_basicColorFactory(this)))
            if (jexc != 0) {
    return 0
    }
            jm_runWaypointPathTask_1__hO__xAdvancedRTSGameLayer(this, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))
            if (jexc != 0) {
    return 0
    }
        }
        jm_clear_0(jm_getPossibleTargetList_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_processTargeting_0(this int64) int64 {
        if jt(jb(jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) && jt((jb(jt(jm_isInSensorRange_2__hUI(this, UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this), jm_getCurrentTargetDistance_0(this))) || jt(jm_isTrackingWaypoint_0(this))))))) {
            if jt(jm_isDestroyed_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this))) {
                jm_targetDestroyed_1__hU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
                if (jexc != 0) {
    return 0
    }
                jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_KILL(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_ORANGE(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                if (jexc != 0) {
    return 0
    }
                jm_clearTarget_0(this)
                if (jexc != 0) {
    return 0
    }
                return 0
            }
            var l_dx int64 = 0
            _ = l_dx
            var l_dy int64 = 0
            _ = l_dy
            if jt(jm_isTrackingWaypoint_0(this)) {
                jm_updateCurrentPathGeographicMapCellPosition_0(this)
                if (jexc != 0) {
    return 0
    }
                var l_point int64 = jm_getMidPoint_0(UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this))
                _ = l_point
                if (jexc != 0) {
    return 0
    }
                l_dx = ji(ji(jm_getXP_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)) + jm_getHalfWidth_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))) - jm_getX_0(l_point))
                if (jexc != 0) {
    return 0
    }
                l_dy = ji(ji(jm_getYP_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)) + jm_getHalfHeight_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))) - jm_getY_0(l_point))
                if (jexc != 0) {
    return 0
    }
                jm_processTargeting_3__hUII(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_dx, l_dy)
                if (jexc != 0) {
    return 0
    }
            } else {
                jm_processTargetingNonWayPoint_3__hUII(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_dx, l_dy)
                if (jexc != 0) {
    return 0
    }
                l_dx = ji((ji(jm_getXP_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)) + jm_getHalfWidth_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))) - (ji(jm_getXP_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)) + jm_getHalfWidth_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)))))
                if (jexc != 0) {
    return 0
    }
                l_dy = ji((ji(jm_getYP_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)) + jm_getHalfHeight_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))) - (ji(jm_getYP_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)) + jm_getHalfHeight_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)))))
                if (jexc != 0) {
    return 0
    }
            }
            jm_trackToDXY_2__hII(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_dx, l_dy)
            if (jexc != 0) {
    return 0
    }
        } else {
            if jt(jm_isDestroyed_0(jm_getParentLayer_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))) {
                jm_wander_0(this)
                if (jexc != 0) {
    return 0
    }
            } else {
                if jt(jgetf_showMoreCaptionStates(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))) {
                    jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_STOP(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_YELLOW(UnitWaypointBehavior2__uget_basicColorFactory(this)))
                    if (jexc != 0) {
    return 0
    }
                }
                jm_allStop_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_updateCurrentPathGeographicMapCellPosition_0(this int64) int64 {
        jm_setLastPathGeographicMapCellPosition_1__hU(this, jm_getCurrentPathGeographicMapCellPosition_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentPathGeographicMapCellPosition_1__hO(this, UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this))
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__uset_nextUnvisitedPathGeographicMapCellPosition(this, jm_getFirstUnvisited_0(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this)))
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior2__uset_afterNextUnvisitedPathGeographicMapCellPosition(this, jm_getAfterIfNotLast_1__hO(UnitWaypointBehavior2__uget_currentGeographicMapCellHistoryP(this), UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getCurrentPathGeographicMapCellPosition_0(this) != UnitWaypointBehavior2__uget_nextUnvisitedPathGeographicMapCellPosition(this))) {
            jm_setStartTimeTNT_0(UnitWaypointBehavior2__uget_progressTimeDelayHelper(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_setWaypointPath_1__pO(this int64, p_waypointLayer int64) int64 {
    var l_waypointLayer int64 = p_waypointLayer
    _ = l_waypointLayer
        if jt(jb(jm_size_0(UnitWaypointBehavior2__uget_waypointPathsListP(this)) != 0)) {
            jm_setCurrentTargetLayerInterface_1__hO__xAdvancedRTSGameLayer(this, l_waypointLayer)
            if (jexc != 0) {
    return 0
    }
            var l_MAX int64 = Integer__sget_MAX_VALUE()
            _ = l_MAX
            jm_setCurrentTargetDistance_1__hI(this, l_MAX)
            if (jexc != 0) {
    return 0
    }
            jm_setRandomGeographicMapCellHistory_1__hU(this, UnitWaypointBehavior2__uget_waypointPathsListP(this))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_visit_1__hU(jm_getWaypoint_0(jm_getWaypointBehavior_0(l_waypointLayer)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
            if (jexc != 0) {
    return 0
    }
            jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), jgetf_ALREADY_THERE_SHORT(UnitWaypointBehavior2__uget_unitWaypointStrings(this)), jgetf_YELLOW(UnitWaypointBehavior2__uget_basicColorFactory(this)))
            if (jexc != 0) {
    return 0
    }
            jm_removeWaypoint_2__hOS__xAdvancedRTSGameLayer_String(this, l_waypointLayer, jgetf_ALREADY_THERE(UnitWaypointBehavior2__uget_unitWaypointStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_runWaypointPathTask_1__pO(this int64, p_waypointLayer int64) int64 {
    var l_waypointLayer int64 = p_waypointLayer
    _ = l_waypointLayer
        jm_setWaypointPathsList_1__hO(this, UnitWaypointBehavior2__sget_runningWaypointPathList())
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isRunning_0(UnitWaypointBehavior2__uget_waypointPathRunnable(this))) {
            jthrow(Exception__new_1(jr_literal(&jls_df16460deb0b, "Should never be running here")))
            if (jexc != 0) {
    return 0
    }
        }
        jm_setRunning_1__hZ(UnitWaypointBehavior2__uget_waypointPathRunnable(this), 1)
        if (jexc != 0) {
    return 0
    }
        jm_setUnitLayer_1__hU(UnitWaypointBehavior2__uget_waypointPathRunnable(this), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
        if (jexc != 0) {
    return 0
    }
        jm_setTargetLayer_1__hO__xAdvancedRTSGameLayer(UnitWaypointBehavior2__uget_waypointPathRunnable(this), l_waypointLayer)
        if (jexc != 0) {
    return 0
    }
        jm_runTask_1__hO(UnitWaypointBehavior2__uget_pathFindingThreadPool(this), UnitWaypointBehavior2__uget_waypointPathRunnable(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_removeWaypoint_2__pOS(this int64, p_waypointLayer int64, p_reason int64) int64 {
    var l_waypointLayer int64 = p_waypointLayer
    _ = l_waypointLayer
    var l_reason int64 = p_reason
    _ = l_reason
        jm_removeWaypoint_4__hUOOS(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, l_waypointLayer, l_reason)
        if (jexc != 0) {
    return 0
    }
        jm_remove_1__hO__xRTSLayer(UnitWaypointBehavior2__uget_targetList(this), l_waypointLayer)
        if (jexc != 0) {
    return 0
    }
        jm_removeWaypointList_3__hUOU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), this, UnitWaypointBehavior2__uget_targetList(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) == l_waypointLayer)) {
            jm_removeWaypointClear_1__hU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
            if (jexc != 0) {
    return 0
    }
            jm_clearTarget_0(this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_clearTarget_0(this int64) int64 {
        jm_clearTarget_1__hU(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this))
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentTargetLayerInterface_1__hU(this, CollidableDestroyableDamageableLayer__s_getNullInstance_0())
        if (jexc != 0) {
    return 0
    }
        jm_setTrackingWaypoint_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        var l_MAX int64 = Integer__sget_MAX_VALUE()
        _ = l_MAX
        jm_setCurrentTargetDistance_1__hI(this, l_MAX)
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hU(TrackingEventHandler__s_getInstance_0(), jm_getTrackingEvent_0(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_isWaypointListEmptyOrOnlyTargets_0(this int64) int64 {
        var l_list int64 = UnitWaypointBehavior2__uget_targetList(this)
        _ = l_list
        if jt(jb(jm_size_0(l_list) == 0)) {
            return 1
        }
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N91934 bool = true
_ = jfirst_N91934
            for {
                if (!jfirst_N91934) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N91934 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_layerInterface int64 = jm_get_1__hI(l_list, l_index)
            _ = l_layerInterface
            if (jexc != 0) {
    break
    }
            if jt(jm_isWaypointListEmptyOrOnlyTargets_0(l_layerInterface)) {
                return 0
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func UnitWaypointBehavior2__m_isCloseRange_2__pOI(this int64, p_layerInterface int64, p_targetDistance int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_targetDistance int64 = p_targetDistance
    _ = l_targetDistance
        return jb(l_targetDistance < ji(UnitWaypointBehavior2__uget_closeRange(this) + jm_getHalfHeight_0(l_layerInterface)))
    return 0
    return 0
}
func UnitWaypointBehavior2__m_isInSensorRange_2__pOI(this int64, p_layerInterface int64, p_targetDistance int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_targetDistance int64 = p_targetDistance
    _ = l_targetDistance
        return jb(l_targetDistance < ji(UnitWaypointBehavior2__uget_sensorRange(this) + jm_getHalfHeight_0(l_layerInterface)))
    return 0
    return 0
}
func UnitWaypointBehavior2__m_getCurrentTargetingStateString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        if jt(jb(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            jm_append_1__hS(l_stringBuffer, UnitWaypointBehavior2__sget_TARGET_LAYER())
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_SPACE(UnitWaypointBehavior2__uget_commonSeps(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_getName_0(UnitWaypointBehavior2__uget_currentTargetLayerInterfaceP(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77657f9bf9a8, " with "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, UnitWaypointBehavior2__sget_TARGET_DISTANCE())
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_SPACE(UnitWaypointBehavior2__uget_commonSeps(this)))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jm_getCurrentTargetDistance_0(this))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func UnitWaypointBehavior2__m_addWaypointFromUser_1__pO(this int64, p_advancedRTSGameLayer int64) int64 {
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
        if jt(jm_isDestroyed_0(l_advancedRTSGameLayer)) {
            jthrow(Exception__new_1(jr_concat(jr_literal(&jls_65000cea5ffd, "Trying to add a dead: "), jr_strOf(l_advancedRTSGameLayer))))
            if (jexc != 0) {
    return 0
    }
        }
        jm_addWaypointFromUser_2__hUO(jgetf_waypoint2LogHelperP(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_advancedRTSGameLayer)
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(UnitWaypointBehavior2__uget_targetList(this))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xAdvancedRTSGameLayer(UnitWaypointBehavior2__uget_targetList(this), l_advancedRTSGameLayer)
        if (jexc != 0) {
    return 0
    }
        jm_clearTarget_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_addBuildingChase_2__pOO(this int64, p_allbinaryLayer int64, p_cellPosition int64) int64 {
    var l_allbinaryLayer int64 = p_allbinaryLayer
    _ = l_allbinaryLayer
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        if jt(jnot(jm_contains_1__hO__xAllBinaryLayer(jm_getList_0(UnitWaypointBehavior2__uget_buildingSteeringVisitor(this)), l_allbinaryLayer))) {
            jm_add_1__hO__xAllBinaryLayer(jm_getList_0(UnitWaypointBehavior2__uget_buildingSteeringVisitor(this)), l_allbinaryLayer)
            if (jexc != 0) {
    return 0
    }
            jm_add_1__hO__xGeographicMapCellPosition(jm_getPositionList_0(UnitWaypointBehavior2__uget_buildingSteeringVisitor(this)), l_cellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jnot(jm_contains_1__hO(jm_getSteeringVisitorList_0(this), UnitWaypointBehavior2__uget_buildingSteeringVisitor(this)))) {
            jm_add_1__hO(jm_getSteeringVisitorList_0(this), UnitWaypointBehavior2__uget_buildingSteeringVisitor(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior2__m_buildingChase_2__pOO(this int64, p_allbinaryLayer int64, p_cellPosition int64) int64 {
    var l_allbinaryLayer int64 = p_allbinaryLayer
    _ = l_allbinaryLayer
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        return jm_buildingChase_2__hOO__xAllBinaryLayer_GeographicMapCellPosition(UnitWaypointBehavior2__uget_associatedAdvancedRTSGameLayer(this), l_allbinaryLayer, l_cellPosition)
    return 0
    return 0
}

// jclass BuildingSteeringVisitor extends SteeringVisitor
// jfield BuildingSteeringVisitor jouter positionList
// jouter BuildingSteeringVisitor UnitWaypointBehavior2
var BuildingSteeringVisitor__sinit int64 = 0
func BuildingSteeringVisitor__clinit() int64 {
    if (BuildingSteeringVisitor__sinit != 0) {
        return 0
    }
    BuildingSteeringVisitor__sinit = 1
    SteeringVisitor__clinit()
    return 0
    return 0
}
func BuildingSteeringVisitor__initFields(this int64) int64 {
    BuildingSteeringVisitor__uset_positionList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BuildingSteeringVisitor__init_1(this int64, p_jouter int64) int64 {
    BuildingSteeringVisitor__uset_jouter(this, p_jouter)
    SteeringVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BuildingSteeringVisitor__initFields(this)
    return 0
}
func BuildingSteeringVisitor__new_1(p_jouter int64) int64 {
    BuildingSteeringVisitor__clinit()
    var this int64 = jnew(jcid_BuildingSteeringVisitor, jsize_BuildingSteeringVisitor)
    _ = this
    BuildingSteeringVisitor__init_1(this, p_jouter)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingSteeringVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
            var l_logUtil int64 = LogUtil__s_getInstance_0()
            _ = l_logUtil
            if (jexc != 0) {
    return 0
    }
            for {
                if jt(jb(jm_size_0(jm_getList_0(this)) > 0)) {
                    var l_allbinaryLayer int64 = jm_get_1__hI(jm_getList_0(this), 0)
                    _ = l_allbinaryLayer
                    if (jexc != 0) {
    break
    }
                    var l_cellPosition int64 = jm_get_1__hI(jm_getPositionList_0(this), 0)
                    _ = l_cellPosition
                    if (jexc != 0) {
    break
    }
                    var l_clear int64 = jm_buildingChase_2__hOO__xAllBinaryLayer_GeographicMapCellPosition(BuildingSteeringVisitor__uget_jouter(this), l_allbinaryLayer, l_cellPosition)
                    _ = l_clear
                    if (jexc != 0) {
    break
    }
                    if jt(l_clear) {
                        jm_clear_0(jm_getList_0(this))
                        if (jexc != 0) {
    break
    }
                        jm_clear_0(BuildingSteeringVisitor__uget_positionList(this))
                        if (jexc != 0) {
    break
    }
                        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
                    }
                    return jgetf_FALSE(BooleanFactory__s_getInstance_0())
                }
                return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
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
                jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_a03dc981f84f, "visit"), l_e)
                if (jexc != 0) {
    return 0
    }
                return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
            }
            if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BuildingSteeringVisitor__m_getPositionList_0(this int64) int64 {
            return BuildingSteeringVisitor__uget_positionList(this)
    return 0
    return 0
}
var jls_da40ac954388 int64 = 0
var jls_433817da9d81 int64 = 0
var jls_40b7693b65f9 int64 = 0
var jls_df16460deb0b int64 = 0
var jls_77657f9bf9a8 int64 = 0
var jls_65000cea5ffd int64 = 0
var jls_a03dc981f84f int64 = 0

