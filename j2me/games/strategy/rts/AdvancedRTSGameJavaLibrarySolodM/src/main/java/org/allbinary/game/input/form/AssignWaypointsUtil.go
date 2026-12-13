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
// jpackage org.allbinary.game.input.form

// jclass AssignWaypointsUtil extends Object
// jfield AssignWaypointsUtil logUtil WAYPOINT_EVENT
var AssignWaypointsUtil__sinit int64 = 0
var AssignWaypointsUtil__sv_instance int64 = 0
func AssignWaypointsUtil__sget_instance() int64 {
    AssignWaypointsUtil__clinit()
    return AssignWaypointsUtil__sv_instance
    return 0
}
func AssignWaypointsUtil__sset_instance(v int64) int64 {
    AssignWaypointsUtil__clinit()
    AssignWaypointsUtil__sv_instance = v
    return v
    return 0
}
func AssignWaypointsUtil__clinit() int64 {
    if (AssignWaypointsUtil__sinit != 0) {
        return 0
    }
    AssignWaypointsUtil__sinit = 1
    Object__clinit()
    AssignWaypointsUtil__sv_instance = AssignWaypointsUtil__new_0()
    return 0
    return 0
}
func AssignWaypointsUtil__initFields(this int64) int64 {
    AssignWaypointsUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AssignWaypointsUtil__uset_WAYPOINT_EVENT(this, RTSLayerEvent__new_1(NullPathFindingLayer__sget_NULL_PATH_FINDING_LAYER()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AssignWaypointsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AssignWaypointsUtil__initFields(this)
    return 0
}
func AssignWaypointsUtil__new_0() int64 {
    AssignWaypointsUtil__clinit()
    var this int64 = jnew(jcid_AssignWaypointsUtil, jsize_AssignWaypointsUtil)
    _ = this
    AssignWaypointsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AssignWaypointsUtil__s_getInstance_0() int64 {
    AssignWaypointsUtil__clinit()
        return AssignWaypointsUtil__sget_instance()
    return 0
    return 0
}
func AssignWaypointsUtil__m_set_2__pOO(this int64, p_unitLayer int64, p_ownerAdvancedRTSGameLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
    var l_ownerAdvancedRTSGameLayer int64 = p_ownerAdvancedRTSGameLayer
    _ = l_ownerAdvancedRTSGameLayer
        for {
            var l_list int64 = jm_getOwnedWaypointList_0(jm_getWaypointBehavior_0(l_ownerAdvancedRTSGameLayer))
            _ = l_list
            if (jexc != 0) {
    break
    }
            var l_unitWaypointBehavior int64 = jm_getWaypointBehavior_0(l_unitLayer)
            _ = l_unitWaypointBehavior
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = ji(jm_size_0(l_list) - 1)
            _ = l_index
                var jfirst_N79143 bool = true
_ = jfirst_N79143
                for {
                    if (!jfirst_N79143) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N79143 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                var l_ownedWaypointLayer int64 = jm_get_1__hI(l_list, l_index)
                _ = l_ownedWaypointLayer
                if (jexc != 0) {
    break
    }
                jm_setRtsLayer_1__hO__xRTSLayer(AssignWaypointsUtil__uget_WAYPOINT_EVENT(this), l_ownedWaypointLayer)
                if (jexc != 0) {
    break
    }
                jm_onWaypointEvent_1__hO(l_unitWaypointBehavior, AssignWaypointsUtil__uget_WAYPOINT_EVENT(this))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            var l_waypointLayer int64 = jm_getWaypointLayer_0(PrimaryWaypointHelper__s_getInstance_0())
            _ = l_waypointLayer
            if (jexc != 0) {
    break
    }
            if jt(jb(l_waypointLayer != NullPathFindingLayer__sget_NULL_PATH_FINDING_LAYER())) {
                jm_setRtsLayer_1__hO__xPathFindingLayerInterface(AssignWaypointsUtil__uget_WAYPOINT_EVENT(this), l_waypointLayer)
                if (jexc != 0) {
    break
    }
                jm_onWaypointEvent_1__hO(l_unitWaypointBehavior, AssignWaypointsUtil__uget_WAYPOINT_EVENT(this))
                if (jexc != 0) {
    break
    }
            }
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
            jm_put_4__hSOSU(AssignWaypointsUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_ab7f497aa8e3, "set"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_ab7f497aa8e3 int64 = 0

