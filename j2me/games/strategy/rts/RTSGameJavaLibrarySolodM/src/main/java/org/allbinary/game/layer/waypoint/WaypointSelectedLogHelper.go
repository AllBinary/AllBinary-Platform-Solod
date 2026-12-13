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

// jclass WaypointSelectedLogHelper extends WaypointLogHelper
// jfield WaypointSelectedLogHelper logUtil commonSeps stringUtil
var WaypointSelectedLogHelper__sinit int64 = 0
var WaypointSelectedLogHelper__sv_instanceC int64 = 0
func WaypointSelectedLogHelper__sget_instanceC() int64 {
    WaypointSelectedLogHelper__clinit()
    return WaypointSelectedLogHelper__sv_instanceC
    return 0
}
func WaypointSelectedLogHelper__sset_instanceC(v int64) int64 {
    WaypointSelectedLogHelper__clinit()
    WaypointSelectedLogHelper__sv_instanceC = v
    return v
    return 0
}
func WaypointSelectedLogHelper__clinit() int64 {
    if (WaypointSelectedLogHelper__sinit != 0) {
        return 0
    }
    WaypointSelectedLogHelper__sinit = 1
    WaypointLogHelper__clinit()
    WaypointSelectedLogHelper__sv_instanceC = WaypointSelectedLogHelper__new_0()
    return 0
    return 0
}
func WaypointSelectedLogHelper__initFields(this int64) int64 {
    WaypointSelectedLogHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    WaypointSelectedLogHelper__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    WaypointSelectedLogHelper__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__init_0(this int64) int64 {
    WaypointLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WaypointSelectedLogHelper__initFields(this)
    return 0
}
func WaypointSelectedLogHelper__new_0() int64 {
    WaypointSelectedLogHelper__clinit()
    var this int64 = jnew(jcid_WaypointSelectedLogHelper, jsize_WaypointSelectedLogHelper)
    _ = this
    WaypointSelectedLogHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointSelectedLogHelper__s_getInstance_0() int64 {
    WaypointSelectedLogHelper__clinit()
        return WaypointSelectedLogHelper__sget_instanceC()
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_onWaypointEvent_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64) int64 {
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
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_56733b797695, " onWaypointEvent: "))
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
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_13878db6c0b3, "onWaypointEvent"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_addWaypointFromBuilding_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64) int64 {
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
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c354bbc3b798, " Adding Waypoint: "))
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
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b1c5f61355eb, "selected: onWaypointEvent"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_addWaypointFromBuildingList_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_advancedRTSGameLayer int64, p_list int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_advancedRTSGameLayer int64 = p_advancedRTSGameLayer
    _ = l_advancedRTSGameLayer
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
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b99bd9b5fada, " Waypoints: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xBasicArrayList(WaypointSelectedLogHelper__uget_stringUtil(this), l_list))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b1c5f61355eb, "selected: onWaypointEvent"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_insertWaypoint_4__pOIOS(this int64, p_associatedAdvancedRTSGameLayer int64, p_index int64, p_rtsLayer int64, p_waypointName int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_index int64 = p_index
    _ = l_index
    var l_rtsLayer int64 = p_rtsLayer
    _ = l_rtsLayer
    var l_waypointName int64 = p_waypointName
    _ = l_waypointName
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(WaypointSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_waypointName)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77a4daff8d6b, " Insert: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_rtsLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5a89a002a9a7, " for Waypoint: "))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_21a9275b289e, "selected: insertWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_insertWaypointList_5__pOIOSO(this int64, p_associatedAdvancedRTSGameLayer int64, p_index int64, p_rtsLayer int64, p_waypointName int64, p_list int64) int64 {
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
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(WaypointSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_waypointName)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77a4daff8d6b, " Insert: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_rtsLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b99bd9b5fada, " Waypoints: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xBasicArrayList(WaypointSelectedLogHelper__uget_stringUtil(this), l_list))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_21a9275b289e, "selected: insertWaypoint"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_setRandomGeographicMapCellHistoryList_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_pathsList int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_pathsList int64 = p_pathsList
    _ = l_pathsList
        var l_size int64 = jm_size_0(l_pathsList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_associatedAdvancedRTSGameLayer))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(WaypointSelectedLogHelper__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_START(CommonLabels__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_size)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0d54c7496f8f, " -> "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xBasicArrayList(WaypointSelectedLogHelper__uget_stringUtil(this), l_pathsList))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_2a692167038f, "selected: setRandomGeographicMapCellHistory"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_moveAwayFromBuilding_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_5d15fe9a3283, " Trying to move away from building"))), this, jr_literal(&jls_687d7f137fc9, "selected: moveAwayFromBuilding"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_needToMove_2__pOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_unitWaypointBehavior int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_unitWaypointBehavior int64 = p_unitWaypointBehavior
    _ = l_unitWaypointBehavior
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jm_getMovementLogicAsString_0(l_unitWaypointBehavior))), this, jr_literal(&jls_0c3f7801f2e5, "needToMove"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_setRandomGeographicMapCellHistory_1__pO(this int64, p_associatedAdvancedRTSGameLayer int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
        jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_88876d39c625, " pathsList is null"))), this, jr_literal(&jls_5315c127bc6c, "setRandomGeographicMapCellHistory"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_setCurrentPathGeographicMapCellPosition_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_existingCurrentPathGeographicMapCellPosition int64, p_currentPathGeographicMapCellPosition int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_existingCurrentPathGeographicMapCellPosition int64 = p_existingCurrentPathGeographicMapCellPosition
    _ = l_existingCurrentPathGeographicMapCellPosition
    var l_currentPathGeographicMapCellPosition int64 = p_currentPathGeographicMapCellPosition
    _ = l_currentPathGeographicMapCellPosition
        if jt(jb(l_existingCurrentPathGeographicMapCellPosition == 0)) {
            jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_384b74d3a938, " currentPathGeographicMapCellPosition: ")), jm_toString_1__hO__xGeographicMapCellPosition(WaypointSelectedLogHelper__uget_stringUtil(this), l_currentPathGeographicMapCellPosition))), this, jr_literal(&jls_d1d05532eca8, "setCurrentPathGeographicMapCellPosition"))
        if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func WaypointSelectedLogHelper__m_setNextUnvisitedPathGeographicMapCellPosition_3__pOOO(this int64, p_associatedAdvancedRTSGameLayer int64, p_existingNextUnvisitedPathGeographicMapCellPosition int64, p_nextUnvisitedPathGeographicMapCellPosition int64) int64 {
    var l_associatedAdvancedRTSGameLayer int64 = p_associatedAdvancedRTSGameLayer
    _ = l_associatedAdvancedRTSGameLayer
    var l_existingNextUnvisitedPathGeographicMapCellPosition int64 = p_existingNextUnvisitedPathGeographicMapCellPosition
    _ = l_existingNextUnvisitedPathGeographicMapCellPosition
    var l_nextUnvisitedPathGeographicMapCellPosition int64 = p_nextUnvisitedPathGeographicMapCellPosition
    _ = l_nextUnvisitedPathGeographicMapCellPosition
        if jt(jb(l_existingNextUnvisitedPathGeographicMapCellPosition != l_nextUnvisitedPathGeographicMapCellPosition)) {
            jm_putF_3__hSOS(WaypointSelectedLogHelper__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_getName_0(l_associatedAdvancedRTSGameLayer)), jr_literal(&jls_6fd71b65cc40, " nextUnvisitedPathGeographicMapCellPosition: ")), jm_toString_1__hO__xGeographicMapCellPosition(WaypointSelectedLogHelper__uget_stringUtil(this), l_nextUnvisitedPathGeographicMapCellPosition))), this, jr_literal(&jls_5c0d7565e8fe, "setNextUnvisitedPathGeographicMapCellPosition"))
        if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_56733b797695 int64 = 0
var jls_1cb5ae945100 int64 = 0
var jls_13878db6c0b3 int64 = 0
var jls_c354bbc3b798 int64 = 0
var jls_b1c5f61355eb int64 = 0
var jls_b99bd9b5fada int64 = 0
var jls_77a4daff8d6b int64 = 0
var jls_5a89a002a9a7 int64 = 0
var jls_21a9275b289e int64 = 0
var jls_0d54c7496f8f int64 = 0
var jls_2a692167038f int64 = 0
var jls_5d15fe9a3283 int64 = 0
var jls_687d7f137fc9 int64 = 0
var jls_0c3f7801f2e5 int64 = 0
var jls_88876d39c625 int64 = 0
var jls_5315c127bc6c int64 = 0
var jls_384b74d3a938 int64 = 0
var jls_d1d05532eca8 int64 = 0
var jls_6fd71b65cc40 int64 = 0
var jls_5c0d7565e8fe int64 = 0

