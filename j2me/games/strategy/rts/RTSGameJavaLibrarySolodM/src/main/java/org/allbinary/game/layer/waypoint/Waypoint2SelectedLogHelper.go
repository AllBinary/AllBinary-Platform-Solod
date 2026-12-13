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

// jclass Waypoint2SelectedLogHelper extends Waypoint2LogHelper
// jfield Waypoint2SelectedLogHelper logUtil commonSeps positionStrings stringUtil ENEMY_POSSIBLE_TARGET CLOSE_RANGE SENSOR_RANGE ONLY_TARGETS SHORTER_THAN_CURRENT_TARGET_DISTANCE CURRENT_TARGET_DESTROYED CURRENT_TARGET_NOT_AVAILABLE PROCESS_POSSIBLE_TARGET
var Waypoint2SelectedLogHelper__sinit int64 = 0
var Waypoint2SelectedLogHelper__sv_instanceC int64 = 0
func Waypoint2SelectedLogHelper__sget_instanceC() int64 {
    Waypoint2SelectedLogHelper__clinit()
    return Waypoint2SelectedLogHelper__sv_instanceC
    return 0
}
func Waypoint2SelectedLogHelper__sset_instanceC(v int64) int64 {
    Waypoint2SelectedLogHelper__clinit()
    Waypoint2SelectedLogHelper__sv_instanceC = v
    return v
    return 0
}
func Waypoint2SelectedLogHelper__clinit() int64 {
    if (Waypoint2SelectedLogHelper__sinit != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__sinit = 1
    Waypoint2LogHelper__clinit()
    Waypoint2SelectedLogHelper__sv_instanceC = Waypoint2SelectedLogHelper__new_0()
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__initFields(this int64) int64 {
    Waypoint2SelectedLogHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_positionStrings(this, PositionStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_ENEMY_POSSIBLE_TARGET(this, jr_literal(&jls_1a705e5029a8, " Enemy Possible Target: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_CLOSE_RANGE(this, jr_literal(&jls_80d640334fd3, "closeRange: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_SENSOR_RANGE(this, jr_literal(&jls_c2a1d6cff95b, " sensorRange: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_ONLY_TARGETS(this, jr_literal(&jls_9aeaf7dfce81, " Only Targets: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_SHORTER_THAN_CURRENT_TARGET_DISTANCE(this, jr_literal(&jls_441d60fc2a82, " isShorterThanCurrentTargetDistance: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_CURRENT_TARGET_DESTROYED(this, jr_literal(&jls_43e58c52bd8b, " isCurrentTargetDestroyed: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_CURRENT_TARGET_NOT_AVAILABLE(this, jr_literal(&jls_9988068ecbdb, " isCurrentTargetNotAvailable: "))
    if (jexc != 0) {
        return 0
    }
    Waypoint2SelectedLogHelper__uset_PROCESS_POSSIBLE_TARGET(this, jr_literal(&jls_9bcc1fcdd19e, "selected: processPossibleTarget1"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__init_0(this int64) int64 {
    Waypoint2LogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return Waypoint2SelectedLogHelper__initFields(this)
    return 0
}
func Waypoint2SelectedLogHelper__new_0() int64 {
    Waypoint2SelectedLogHelper__clinit()
    var this int64 = jnew(jcid_Waypoint2SelectedLogHelper, jsize_Waypoint2SelectedLogHelper)
    _ = this
    Waypoint2SelectedLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Waypoint2SelectedLogHelper__s_getInstance_0() int64 {
    Waypoint2SelectedLogHelper__clinit()
        return Waypoint2SelectedLogHelper__sget_instanceC()
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_initRange_3__pOII(this int64, p_associatedAdvancedRTSGameLayer int64, p_closeRange int64, p_sensorRange int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_closeRange int64 = p_closeRange
    _ = l_closeRange
    var l_sensorRange int64 = p_sensorRange
    _ = l_sensorRange
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_CLOSE_RANGE(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_closeRange)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_SENSOR_RANGE(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_sensorRange)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_368a48e8f951, "selected: initRange"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processPossibleTarget_6__pOOOIZZ(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64, p_layerInterface int64, p_anotherTargetDistance int64, p_isShorterThanCurrentTargetDistance int64, p_isCurrentTargetDestroyed int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
    var l_isShorterThanCurrentTargetDistance int64 = p_isShorterThanCurrentTargetDistance
    _ = l_isShorterThanCurrentTargetDistance
    var l_isCurrentTargetDestroyed int64 = p_isCurrentTargetDestroyed
    _ = l_isCurrentTargetDestroyed
        if jt(jb(jt(jm_isWaypointListEmptyOrOnlyTargets_0(l_waypointBehaviorBase)) && jt(jm_isInSensorRange_2__hOI__xCollidableDestroyableDamageableLayer_int(l_waypointBehaviorBase, l_layerInterface, l_anotherTargetDistance)))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_ONLY_TARGETS(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, jm_isWaypointListEmptyOrOnlyTargets_0(l_waypointBehaviorBase))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_SHORTER_THAN_CURRENT_TARGET_DISTANCE(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, l_isShorterThanCurrentTargetDistance)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_CURRENT_TARGET_DESTROYED(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, l_isCurrentTargetDestroyed)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_CURRENT_TARGET_NOT_AVAILABLE(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, (jb(jm_getCurrentTargetLayerInterface_0(l_waypointBehaviorBase) == 0)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, Waypoint2SelectedLogHelper__uget_PROCESS_POSSIBLE_TARGET(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processSetTarget_4__pOOOI(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64, p_layerInterface int64, p_anotherTargetDistance int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getCurrentTargetingStateString_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_ENEMY_POSSIBLE_TARGET(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_layerInterface))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ba67e1cb1292, " anotherTargetDistance: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_anotherTargetDistance)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_db5ab1b68dd2, "selected: processPossibleTarget2"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processPossibleTargetCloser_4__pOOOI(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64, p_layerInterface int64, p_anotherTargetDistance int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getCurrentTargetingStateString_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, Waypoint2SelectedLogHelper__uget_ENEMY_POSSIBLE_TARGET(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_layerInterface))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ba67e1cb1292, " anotherTargetDistance: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_anotherTargetDistance)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_2932d1b78e85, "selected: processPossibleTarget3"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_setTarget_4__pOOOI(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64, p_layerInterface int64, p_anotherTargetDistance int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_anotherTargetDistance int64 = p_anotherTargetDistance
    _ = l_anotherTargetDistance
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6772fb4ca548, " targeting: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_layerInterface))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9ebda68ba89a, " at: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_anotherTargetDistance)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d4c1b24142e0, " instead of: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getCurrentTargetingStateString_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b0209900d846, "selected: setTarget"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_setTargetPath_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jr_literal(&jls_7a8df1daa95f, "Target Destroyed"), this, jr_literal(&jls_616f5d27d966, "selected: setTargetPath"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_setTargetPathIgnoreNewPath_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c0eef313be32, " Set Path To Target: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getCurrentTargetLayerInterface_0(l_waypointBehaviorBase)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(Waypoint2SelectedLogHelper__uget_stringUtil(this), jm_getCurrentTargetLayerInterface_0(l_waypointBehaviorBase)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_616f5d27d966, "selected: setTargetPath"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processWaypoint_4__pOOOI(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64, p_targetLayer int64, p_size int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
    var l_targetLayer int64 = p_targetLayer
    _ = l_targetLayer
    var l_size int64 = p_size
    _ = l_size
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_72c987fb9f27, " Size: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_size)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_80384ec14eea, " Waypoint: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_targetLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_679ddc614136, " Target: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(Waypoint2SelectedLogHelper__uget_stringUtil(this), jm_getCurrentTargetLayerInterface_0(l_waypointBehaviorBase)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3f7acde734d7, " isTrackingWaypoint: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isTrackingWaypoint_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_aff9abe81491, " WaypointOverridesAttacking: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isWaypointOverridesAttacking_0(l_waypointBehaviorBase))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_34b1ccc387ec, "selected: processWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processWaypointTracked_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_waypointBehaviorBase int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_waypointBehaviorBase int64 = p_waypointBehaviorBase
    _ = l_waypointBehaviorBase
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_384b74d3a938, " currentPathGeographicMapCellPosition: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(Waypoint2SelectedLogHelper__uget_stringUtil(this), jm_getCurrentPathGeographicMapCellPosition_0(l_waypointBehaviorBase)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6fd71b65cc40, " nextUnvisitedPathGeographicMapCellPosition: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(Waypoint2SelectedLogHelper__uget_stringUtil(this), jm_getNextUnvisitedPathGeographicMapCellPosition_0(l_waypointBehaviorBase)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_294d672f9aca, " Tracked: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(Waypoint2SelectedLogHelper__uget_stringUtil(this), jm_getTracked_0(jm_getCurrentGeographicMapCellHistory_0(l_waypointBehaviorBase))))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_34b1ccc387ec, "selected: processWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processWaypointTrackedVisit_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_geographicMapCellPosition int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cf142c9a0da, " Visited: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xGeographicMapCellPosition(Waypoint2SelectedLogHelper__uget_stringUtil(this), l_geographicMapCellPosition))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_34b1ccc387ec, "selected: processWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processWaypointTrackedWithoutProgress_2__pOS(this int64, p_associatedAdvancedRTSGameLayer int64, p_reason int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_reason int64 = p_reason
    _ = l_reason
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), l_reason)), this, jr_literal(&jls_4e52b9a48288, "turnTo"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_wander_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_getName_0(l_associatedAdvancedRTSGameLayer), this, jr_literal(&jls_7f63152788c8, "wander"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_targetDestroyed_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_ecba44faf09c, " Target Destroyed"))), this, jr_literal(&jls_9dfd3b99e2e6, "selected: processTargeting"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processTargeting_3__pOII(this int64, p_associatedAdvancedRTSGameLayer int64, p_dx int64, p_dy int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DX_LABEL(Waypoint2SelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dx)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DY_LABEL(Waypoint2SelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dy)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_9dfd3b99e2e6, "selected: processTargeting"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_processTargetingNonWayPoint_3__pOII(this int64, p_associatedAdvancedRTSGameLayer int64, p_dx int64, p_dy int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4661b8344112, " Targeting Non Waypoint "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DX_LABEL(Waypoint2SelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dx)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_DY_LABEL(Waypoint2SelectedLogHelper__uget_positionStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_dy)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_9dfd3b99e2e6, "selected: processTargeting"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_removeWaypoint_4__pOOOS(this int64, p_associatedAdvancedRTSGameLayer int64, p_unitWaypointBehavior2 int64, p_waypointLayer int64, p_reason int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_unitWaypointBehavior2 int64 = p_unitWaypointBehavior2
    _ = l_unitWaypointBehavior2
    var l_waypointLayer int64 = p_waypointLayer
    _ = l_waypointLayer
    var l_reason int64 = p_reason
    _ = l_reason
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_unitWaypointBehavior2))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ea4d282f739f, " remove: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_waypointLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_caa6942a5707, " because: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_reason)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_db3d7e9259c5, "selected: removeWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_removeWaypointList_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_unitWaypointBehavior2 int64, p_list int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_unitWaypointBehavior2 int64 = p_unitWaypointBehavior2
    _ = l_unitWaypointBehavior2
    var l_list int64 = p_list
    _ = l_list
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(Waypoint2SelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_unitWaypointBehavior2))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b99bd9b5fada, " Waypoints: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xBasicArrayList(Waypoint2SelectedLogHelper__uget_stringUtil(this), l_list))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_db3d7e9259c5, "selected: removeWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_removeWaypointClear_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_b47b03af6408, " Clearing removed waypoint"))), this, jr_literal(&jls_db3d7e9259c5, "selected: removeWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_clearTarget_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_47e20b29b3e0, " Cleared Target"))), this, jr_literal(&jls_19386892bb89, "selected: clearTarget"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_addWaypointFromUser_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_73cff03b557f, " Adding Waypoint to Selected: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_advancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getParentLayer_0(l_advancedRTSGameLayer) != 0)) {
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1cb5ae945100, " With Parent: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getParentLayer_0(l_advancedRTSGameLayer)))
            if (jexc != 0) {
    return 0
    }
        }
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b1c5f61355eb, "selected: onWaypointEvent"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Waypoint2SelectedLogHelper__m_targetMovedSoRetarget_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(Waypoint2SelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_50f112b3f36a, " - target moved so retargeting"))), this, jr_literal(&jls_4e52b9a48288, "turnTo"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_1a705e5029a8 int64 = 0
var jls_80d640334fd3 int64 = 0
var jls_c2a1d6cff95b int64 = 0
var jls_9aeaf7dfce81 int64 = 0
var jls_441d60fc2a82 int64 = 0
var jls_43e58c52bd8b int64 = 0
var jls_9988068ecbdb int64 = 0
var jls_9bcc1fcdd19e int64 = 0
var jls_368a48e8f951 int64 = 0
var jls_ba67e1cb1292 int64 = 0
var jls_db5ab1b68dd2 int64 = 0
var jls_2932d1b78e85 int64 = 0
var jls_6772fb4ca548 int64 = 0
var jls_9ebda68ba89a int64 = 0
var jls_d4c1b24142e0 int64 = 0
var jls_b0209900d846 int64 = 0
var jls_7a8df1daa95f int64 = 0
var jls_616f5d27d966 int64 = 0
var jls_c0eef313be32 int64 = 0
var jls_72c987fb9f27 int64 = 0
var jls_80384ec14eea int64 = 0
var jls_679ddc614136 int64 = 0
var jls_3f7acde734d7 int64 = 0
var jls_aff9abe81491 int64 = 0
var jls_34b1ccc387ec int64 = 0
var jls_384b74d3a938 int64 = 0
var jls_6fd71b65cc40 int64 = 0
var jls_294d672f9aca int64 = 0
var jls_2cf142c9a0da int64 = 0
var jls_4e52b9a48288 int64 = 0
var jls_7f63152788c8 int64 = 0
var jls_ecba44faf09c int64 = 0
var jls_9dfd3b99e2e6 int64 = 0
var jls_4661b8344112 int64 = 0
var jls_ea4d282f739f int64 = 0
var jls_caa6942a5707 int64 = 0
var jls_db3d7e9259c5 int64 = 0
var jls_b99bd9b5fada int64 = 0
var jls_b47b03af6408 int64 = 0
var jls_47e20b29b3e0 int64 = 0
var jls_19386892bb89 int64 = 0
var jls_73cff03b557f int64 = 0
var jls_1cb5ae945100 int64 = 0
var jls_b1c5f61355eb int64 = 0
var jls_50f112b3f36a int64 = 0

