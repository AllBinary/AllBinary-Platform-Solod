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

// jclass UnitWaypointBehavior extends WaypointBehaviorBase implements WaypointEventListenerInterface
// jfield UnitWaypointBehavior commonSeps unitWaypointStrings longWeaponRange sensorAction completeTimeDelayHelper currentGeographicMapCellHistoryP lastPathGeographicMapCellPosition currentPathGeographicMapCellPosition FAKE_WAYPOINT_LAYER targetList possibleTargetList associatedAdvancedRTSGameLayer moving movingFromStopped waypointPathsListP currentTargetDistance currentTargetLayerInterfaceP trackingWaypoint repeatedToLong
var UnitWaypointBehavior__sinit int64 = 0
func UnitWaypointBehavior__clinit() int64 {
    if (UnitWaypointBehavior__sinit != 0) {
        return 0
    }
    UnitWaypointBehavior__sinit = 1
    WaypointBehaviorBase__clinit()
    return 0
    return 0
}
func UnitWaypointBehavior__initFields(this int64) int64 {
    UnitWaypointBehavior__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_unitWaypointStrings(this, UnitWaypointStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_longWeaponRange(this, 0)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_sensorAction(this, jgetf_ATTACK(SensorActionFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_lastPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_currentPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_moving(this, 0)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_movingFromStopped(this, 0)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_waypointPathsListP(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_currentTargetDistance(this, Integer__sget_MAX_VALUE())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_currentTargetLayerInterfaceP(this, CollidableDestroyableDamageableLayer__s_getNullInstance_0())
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__uset_repeatedToLong(this, TimeDelayHelper__new_1(22000))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior__init_2(this int64, p_associatedAdvancedRTSGameLayer int64, p_fakeWaypoint int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_fakeWaypoint int64 = p_fakeWaypoint
    _ = l_fakeWaypoint
    WaypointBehaviorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UnitWaypointBehavior__initFields(this)
        UnitWaypointBehavior__uset_associatedAdvancedRTSGameLayer(this, l_associatedAdvancedRTSGameLayer)
        UnitWaypointBehavior__uset_completeTimeDelayHelper(this, TimeDelayHelper__new_1(30000))
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior__uset_targetList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior__uset_possibleTargetList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
        jm_setWaypointPathsList_1__hU(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior__uset_currentGeographicMapCellHistoryP(this, GeographicMapCellHistory__new_0())
        if (jexc != 0) {
    return 0
    }
        UnitWaypointBehavior__uset_FAKE_WAYPOINT_LAYER(this, l_fakeWaypoint)
    return 0
    return 0
}
func UnitWaypointBehavior__new_2(p_associatedAdvancedRTSGameLayer int64, p_fakeWaypoint int64) int64 {
    UnitWaypointBehavior__clinit()
    var this int64 = jnew(jcid_UnitWaypointBehavior, jsize_UnitWaypointBehavior)
    _ = this
    UnitWaypointBehavior__init_2(this, p_associatedAdvancedRTSGameLayer, p_fakeWaypoint)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UnitWaypointBehavior__m_initRange_1__pI(this int64, p_weaponRange int64) int64 {
    var l_weaponRange int64 = p_weaponRange
    _ = l_weaponRange
        UnitWaypointBehavior__uset_longWeaponRange(this, jidiv(l_weaponRange, 2))
    return 0
    return 0
}
func UnitWaypointBehavior__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior__m_onWaypointEvent_1__pO(this int64, p_event int64) int64 {
    var l_event int64 = p_event
    _ = l_event
        var l_advancedRTSGameLayer int64 = jm_getRtsLayer_0(l_event)
        _ = l_advancedRTSGameLayer
        if (jexc != 0) {
    return 0
    }
        jm_onWaypointEvent_2__hOO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_advancedRTSGameLayer)
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isSelected_0(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this))) {
            jm_addWaypointFromUser_1__hO__xAdvancedRTSGameLayer(this, l_advancedRTSGameLayer)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jm_shouldAddWaypointFromBuilding_0(l_advancedRTSGameLayer)) {
            jm_addWaypointFromBuilding_1__hO__xAdvancedRTSGameLayer(this, l_advancedRTSGameLayer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior__m_addWaypointFromUser_1__pO(this int64, p_advancedRTSGameLayer int64) int64 {
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
    return 0
    return 0
}
func UnitWaypointBehavior__m_addWaypointFromBuilding_1__pO(this int64, p_advancedRTSGameLayer int64) int64 {
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
        if jt(jb(jt(jb(l_advancedRTSGameLayer == jm_getWaypointLayer_0(PrimaryWaypointHelper__s_getInstance_0()))) || jt(jb(jm_getParentLayer_0(l_advancedRTSGameLayer) == jm_getParentLayer_0(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)))))) {
            if jt(jnot(jm_contains_1__hO__xAdvancedRTSGameLayer(UnitWaypointBehavior__uget_targetList(this), l_advancedRTSGameLayer))) {
                jm_addWaypointFromBuilding_2__hOO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_advancedRTSGameLayer)
                if (jexc != 0) {
    return 0
    }
                if jt(jm_isDestroyed_0(l_advancedRTSGameLayer)) {
                    jthrow(Exception__new_1(jr_concat(jr_literal(&jls_65000cea5ffd, "Trying to add a dead: "), jr_strOf(l_advancedRTSGameLayer))))
                    if (jexc != 0) {
    return 0
    }
                }
                jm_add_1__hO__xAdvancedRTSGameLayer(UnitWaypointBehavior__uget_targetList(this), l_advancedRTSGameLayer)
                if (jexc != 0) {
    return 0
    }
                jm_addWaypointFromBuildingList_3__hOOO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_advancedRTSGameLayer, UnitWaypointBehavior__uget_targetList(this))
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior__m_isWaypointListEmptyOrOnlyTargets_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func UnitWaypointBehavior__m_insertWaypoint_2__pIO(this int64, p_index int64, p_rtsLayer int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        if jt(jm_canInsertWaypoint_2__hIO__xint_CollidableDestroyableDamageableLayer(this, l_index, l_rtsLayer)) {
            jm_insertWaypoint_4__hOIOS(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_index, l_rtsLayer, jm_getName_0(this))
            if (jexc != 0) {
    return 0
    }
            if jt(jm_isDestroyed_0(l_rtsLayer)) {
                jthrow(Exception__new_1(jr_concat(jr_literal(&jls_65000cea5ffd, "Trying to add a dead: "), jr_strOf(l_rtsLayer))))
                if (jexc != 0) {
    return 0
    }
            }
            jm_addAt_2__hIO__xint_CollidableDestroyableDamageableLayer(UnitWaypointBehavior__uget_targetList(this), l_index, l_rtsLayer)
            if (jexc != 0) {
    return 0
    }
            jm_insertWaypointList_5__hOIOSO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_index, l_rtsLayer, jm_getName_0(this), UnitWaypointBehavior__uget_targetList(this))
            if (jexc != 0) {
    return 0
    }
            return 1
        }
        return 0
    return 0
    return 0
}
func UnitWaypointBehavior__m_move_0(this int64) int64 {
        if jt(jm_isMoving_0(this)) {
            jm_setMovingFromStopped_1__hZ(this, 0)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setMovingFromStopped_1__hZ(this, 1)
            if (jexc != 0) {
    return 0
    }
        }
        jm_setMoving_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior__m_setRandomGeographicMapCellHistory_1__pO(this int64, p_pathsList int64) int64 {
    var l_pathsList int64 = p_pathsList
    _ = l_pathsList
        var l_size int64 = jm_size_0(l_pathsList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        jm_setRandomGeographicMapCellHistoryList_2__hOO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_pathsList)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_size > 0)) {
            var l_geographicMapCellPositionBasicArrayList int64 = jm_getRandom_1__hO__xBasicArrayList(BasicArrayListUtil__s_getInstance_0(), l_pathsList)
            _ = l_geographicMapCellPositionBasicArrayList
            if (jexc != 0) {
    return 0
    }
            jm_setGeographicMapCellHistoryPath_1__hO__xBasicArrayList(this, l_geographicMapCellPositionBasicArrayList)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UnitWaypointBehavior__m_setGeographicMapCellHistoryPath_1__pO(this int64, p_geographicMapCellPositionBasicArrayList int64) int64 {
    var l_geographicMapCellPositionBasicArrayList int64 = p_geographicMapCellPositionBasicArrayList
    _ = l_geographicMapCellPositionBasicArrayList
        UnitWaypointBehavior__uset_lastPathGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
        if jt(jgetf_showMoreCaptionStates(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this))) {
            jm_update_2__hSU(jm_getCaptionAnimationHelper_0(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), jgetf_PATHING(UnitWaypointBehavior__uget_unitWaypointStrings(this)), jgetf_GREEN(BasicColorFactory__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        jm_init_0(UnitWaypointBehavior__uget_currentGeographicMapCellHistoryP(this))
        if (jexc != 0) {
    return 0
    }
        jm_init_2__hOO(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), UnitWaypointBehavior__uget_currentGeographicMapCellHistoryP(this), l_geographicMapCellPositionBasicArrayList)
        if (jexc != 0) {
    return 0
    }
        jm_setTrackingWaypoint_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
        jm_setStartTimeTNT_0(jm_getCompleteTimeDelayHelper_0(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UnitWaypointBehavior__m_canInsertWaypoint_2__pIO(this int64, p_index int64, p_rtsLayer int64) int64 {
    var l_index int64 = p_index
    _ = l_index
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
        if jt(jb(jm_size_0(UnitWaypointBehavior__uget_targetList(this)) > 4)) {
        } else if jt(jm_contains_1__hO__xCollidableDestroyableDamageableLayer(UnitWaypointBehavior__uget_targetList(this), l_rtsLayer)) {
        } else {
            return 1
        }
        return 0
    return 0
    return 0
}
func UnitWaypointBehavior__m_addBuildingChase_2__pOO(this int64, p_allbinaryLayer int64, p_cellPosition int64) int64 {
    var l_allbinaryLayer int64 = p_allbinaryLayer
    _ = l_allbinaryLayer
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
    return 0
    return 0
}
func UnitWaypointBehavior__m_moveAwayFromBuilding_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        var l_geographicMapCellPosition int64 = jm_getCurrentGeographicMapCellPosition_0(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this))
        _ = l_geographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = jm_getOccupyingGeographicMapCellPositionList_0(jgetf_geographicMapCellPositionAreaBase(l_buildingLayer))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        if jt(jm_contains_1__hO__xGeographicMapCellPosition(l_list, l_geographicMapCellPosition)) {
            if jt(jm_insertWaypoint_2__hIO(this, 0, UnitWaypointBehavior__uget_FAKE_WAYPOINT_LAYER(this))) {
                jm_moveAwayFromBuilding_1__hO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this))
                if (jexc != 0) {
    return 0
    }
                jm_setCurrentTargetLayerInterface_1__hO__xCollidableDestroyableDamageableLayer(this, UnitWaypointBehavior__uget_FAKE_WAYPOINT_LAYER(this))
                if (jexc != 0) {
    return 0
    }
                var l_pathsList int64 = jm_getMoveOutOfBuildAreaPath_1__hO__xGeographicMapCellPosition(l_buildingLayer, l_geographicMapCellPosition)
                _ = l_pathsList
                if (jexc != 0) {
    return 0
    }
                jm_setClosestGeographicMapCellHistory_1__hO__xBasicArrayList(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), l_pathsList)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func UnitWaypointBehavior__m_needToMove_0(this int64) int64 {
        jm_needToMove_2__hOO(jgetf_waypointLogHelperP(UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this)), UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this), this)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jm_isTrackingWaypoint_0(this)) || jt(jb(UnitWaypointBehavior__uget_sensorAction(this) == jgetf_EVADE(SensorActionFactory__s_getInstance_0()))))) || jt((jb(jt(jb(UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) && jt(jb(jm_getCurrentTargetDistance_0(this) >= ji(UnitWaypointBehavior__uget_longWeaponRange(this) + jm_getHalfHeight_0(UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this)))))))))) {
            jm_setStartTimeTNT_0(UnitWaypointBehavior__uget_repeatedToLong(this))
            if (jexc != 0) {
    return 0
    }
            return 1
        }
        if jt(jm_isTimeTNT_0(UnitWaypointBehavior__uget_repeatedToLong(this))) {
            var l_message int64 = jr_concat(jr_literal(&jls_e65549206e7d, "Repeating too long: "), jr_strOf(jm_getMovementLogicAsString_0(this)))
            _ = l_message
            if (jexc != 0) {
    return 0
    }
            ForcedLogUtil__s_log_2__hSO(l_message, UnitWaypointBehavior__uget_associatedAdvancedRTSGameLayer(this))
            if (jexc != 0) {
    return 0
    }
        }
        return 0
    return 0
    return 0
}
func UnitWaypointBehavior__m_getMovementLogicAsString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c9a5459dd9fb, "isTrackingWaypoint: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isTrackingWaypoint_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bfe36a3b4637, " sensorAction: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_name(UnitWaypointBehavior__uget_sensorAction(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c9ce68678661, " getCurrentTargetLayerInterface: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this) != CollidableDestroyableDamageableLayer__s_getNullInstance_0())) {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4a3ae8c31ead, " Target Range: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jm_getCurrentTargetDistance_0(this))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_167ba78e4d8f, " >= "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, ji(UnitWaypointBehavior__uget_longWeaponRange(this) + jm_getHalfHeight_0(UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this))))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func UnitWaypointBehavior__m_isMovingFromStopped_0(this int64) int64 {
        return UnitWaypointBehavior__uget_movingFromStopped(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setMovingFromStopped_1__pZ(this int64, p_movingFromStopped int64) int64 {
    var l_movingFromStopped int64 = p_movingFromStopped
    _ = l_movingFromStopped
        UnitWaypointBehavior__uset_movingFromStopped(this, l_movingFromStopped)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setWaypointPathsList_1__pO(this int64, p_waypointPathsList int64) int64 {
    var l_waypointPathsList int64 = p_waypointPathsList
    _ = l_waypointPathsList
        UnitWaypointBehavior__uset_waypointPathsListP(this, l_waypointPathsList)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getWaypointPathsList_0(this int64) int64 {
        return UnitWaypointBehavior__uget_waypointPathsListP(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_isMoving_0(this int64) int64 {
        return UnitWaypointBehavior__uget_moving(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setMoving_1__pZ(this int64, p_moving int64) int64 {
    var l_moving int64 = p_moving
    _ = l_moving
        UnitWaypointBehavior__uset_moving(this, l_moving)
    return 0
    return 0
}
func UnitWaypointBehavior__m_isTrackingWaypoint_0(this int64) int64 {
        return UnitWaypointBehavior__uget_trackingWaypoint(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getPossibleTargetList_0(this int64) int64 {
        return UnitWaypointBehavior__uget_possibleTargetList(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setLastPathGeographicMapCellPosition_1__pO(this int64, p_lastPathGeographicMapCellPosition int64) int64 {
    var l_lastPathGeographicMapCellPosition int64 = p_lastPathGeographicMapCellPosition
    _ = l_lastPathGeographicMapCellPosition
        UnitWaypointBehavior__uset_lastPathGeographicMapCellPosition(this, l_lastPathGeographicMapCellPosition)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getLastPathGeographicMapCellPosition_0(this int64) int64 {
        return UnitWaypointBehavior__uget_lastPathGeographicMapCellPosition(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setCurrentPathGeographicMapCellPosition_1__pO(this int64, p_currentPathGeographicMapCellPosition int64) int64 {
    var l_currentPathGeographicMapCellPosition int64 = p_currentPathGeographicMapCellPosition
    _ = l_currentPathGeographicMapCellPosition
        UnitWaypointBehavior__uset_currentPathGeographicMapCellPosition(this, l_currentPathGeographicMapCellPosition)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getCurrentPathGeographicMapCellPosition_0(this int64) int64 {
        return UnitWaypointBehavior__uget_currentPathGeographicMapCellPosition(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setSensorAction_1__pO(this int64, p_sensorAction int64) int64 {
    var l_sensorAction int64 = p_sensorAction
    _ = l_sensorAction
        UnitWaypointBehavior__uset_sensorAction(this, l_sensorAction)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getSensorAction_0(this int64) int64 {
        return UnitWaypointBehavior__uget_sensorAction(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setCurrentTargetLayerInterface_1__pO(this int64, p_currentTargetLayerInterface int64) int64 {
    var l_currentTargetLayerInterface int64 = p_currentTargetLayerInterface
    _ = l_currentTargetLayerInterface
        UnitWaypointBehavior__uset_currentTargetLayerInterfaceP(this, l_currentTargetLayerInterface)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getCurrentTargetLayerInterface_0(this int64) int64 {
        return UnitWaypointBehavior__uget_currentTargetLayerInterfaceP(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setCurrentTargetDistance_1__pI(this int64, p_currentTargetDistance int64) int64 {
    var l_currentTargetDistance int64 = p_currentTargetDistance
    _ = l_currentTargetDistance
        UnitWaypointBehavior__uset_currentTargetDistance(this, l_currentTargetDistance)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getCurrentTargetDistance_0(this int64) int64 {
        return UnitWaypointBehavior__uget_currentTargetDistance(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getCompleteTimeDelayHelper_0(this int64) int64 {
        return UnitWaypointBehavior__uget_completeTimeDelayHelper(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_getCurrentGeographicMapCellHistory_0(this int64) int64 {
        return UnitWaypointBehavior__uget_currentGeographicMapCellHistoryP(this)
    return 0
    return 0
}
func UnitWaypointBehavior__m_setTrackingWaypoint_1__pZ(this int64, p_trackingWaypoint int64) int64 {
    var l_trackingWaypoint int64 = p_trackingWaypoint
    _ = l_trackingWaypoint
        UnitWaypointBehavior__uset_trackingWaypoint(this, l_trackingWaypoint)
    return 0
    return 0
}
var jls_65000cea5ffd int64 = 0
var jls_e65549206e7d int64 = 0
var jls_c9a5459dd9fb int64 = 0
var jls_bfe36a3b4637 int64 = 0
var jls_c9ce68678661 int64 = 0
var jls_4a3ae8c31ead int64 = 0
var jls_167ba78e4d8f int64 = 0

