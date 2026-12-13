// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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

// jclass UnitWaypointStrings extends Object
// jfield UnitWaypointStrings PATHING WANDERING THINKING THINKING_ABOUT_TARGET TARGET KILL STOP WAYPOINT_DESTROYED_SHORT WAYPOINT_DESTROYED ALL_VISITED_SHORT ALL_VISITED ALREADY_THERE_SHORT ALREADY_THERE NEXT_PATH_NODE _ALL_VISITED_SHORT _ALREADY_THERE_SHORT VISITED_MOST_OF_THE_PATH RETURNING_AS_WAYPOINT_PATH_LIST
var UnitWaypointStrings__sinit int64 = 0
var UnitWaypointStrings__sv_instance int64 = 0
func UnitWaypointStrings__sget_instance() int64 {
    UnitWaypointStrings__clinit()
    return UnitWaypointStrings__sv_instance
    return 0
}
func UnitWaypointStrings__sset_instance(v int64) int64 {
    UnitWaypointStrings__clinit()
    UnitWaypointStrings__sv_instance = v
    return v
    return 0
}
func UnitWaypointStrings__clinit() int64 {
    if (UnitWaypointStrings__sinit != 0) {
        return 0
    }
    UnitWaypointStrings__sinit = 1
    Object__clinit()
    UnitWaypointStrings__sv_instance = UnitWaypointStrings__new_0()
    return 0
    return 0
}
func UnitWaypointStrings__initFields(this int64) int64 {
    UnitWaypointStrings__uset_PATHING(this, jr_literal(&jls_ac8f9a80a1ed, "Pathing"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_WANDERING(this, jr_literal(&jls_8b05edff7a3e, "Order?"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_THINKING(this, jr_literal(&jls_cf3ee98b9b73, "Thinking"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_THINKING_ABOUT_TARGET(this, jr_literal(&jls_2889b3961d41, "Hmmm"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_TARGET(this, jr_literal(&jls_cbd23a0bf0aa, "Target"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_KILL(this, jr_literal(&jls_89eeac434518, "Kill!"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_STOP(this, jr_literal(&jls_fdcb3abb537f, "Stop"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_WAYPOINT_DESTROYED_SHORT(this, jr_literal(&jls_c01d8d6d28fa, "Uh Oh"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_WAYPOINT_DESTROYED(this, jr_literal(&jls_3dd90225af16, "Waypoint Destroyed"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_ALL_VISITED_SHORT(this, jr_literal(&jls_46675b4f28bc, "Arrived"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_ALL_VISITED(this, jr_literal(&jls_65fbd74b70fb, "All Visited"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_ALREADY_THERE_SHORT(this, jr_literal(&jls_47c04345d565, "Again?"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_ALREADY_THERE(this, jr_literal(&jls_93d065638e7b, "Already There"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_NEXT_PATH_NODE(this, jr_concat(jgetf_NEXT(CommonLabels__s_getInstance_0()), jr_literal(&jls_591ceca13ad6, " Path Node")))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset__ALL_VISITED_SHORT(this, jr_literal(&jls_33e466df7e72, " Arrived"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset__ALREADY_THERE_SHORT(this, jr_literal(&jls_868d50fa5f79, " Again?"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_VISITED_MOST_OF_THE_PATH(this, jr_literal(&jls_889bd57363f6, " visited most of the path"))
    if (jexc != 0) {
        return 0
    }
    UnitWaypointStrings__uset_RETURNING_AS_WAYPOINT_PATH_LIST(this, jr_literal(&jls_d6b0d60a50d1, " returning as waypointPathsList was runningWaypointPathList"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UnitWaypointStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return UnitWaypointStrings__initFields(this)
    return 0
}
func UnitWaypointStrings__new_0() int64 {
    UnitWaypointStrings__clinit()
    var this int64 = jnew(jcid_UnitWaypointStrings, jsize_UnitWaypointStrings)
    _ = this
    UnitWaypointStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UnitWaypointStrings__s_getInstance_0() int64 {
    UnitWaypointStrings__clinit()
        return UnitWaypointStrings__sget_instance()
    return 0
    return 0
}
var jls_ac8f9a80a1ed int64 = 0
var jls_8b05edff7a3e int64 = 0
var jls_cf3ee98b9b73 int64 = 0
var jls_2889b3961d41 int64 = 0
var jls_cbd23a0bf0aa int64 = 0
var jls_89eeac434518 int64 = 0
var jls_fdcb3abb537f int64 = 0
var jls_c01d8d6d28fa int64 = 0
var jls_3dd90225af16 int64 = 0
var jls_46675b4f28bc int64 = 0
var jls_65fbd74b70fb int64 = 0
var jls_47c04345d565 int64 = 0
var jls_93d065638e7b int64 = 0
var jls_591ceca13ad6 int64 = 0
var jls_33e466df7e72 int64 = 0
var jls_868d50fa5f79 int64 = 0
var jls_889bd57363f6 int64 = 0
var jls_d6b0d60a50d1 int64 = 0

