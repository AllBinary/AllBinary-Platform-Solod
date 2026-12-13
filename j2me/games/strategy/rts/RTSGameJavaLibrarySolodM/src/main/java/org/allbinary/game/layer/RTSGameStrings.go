// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass RTSGameStrings extends Object
// jfield RTSGameStrings DRAG_TO_SPOT NOT_YOURS NEW_UNIT NEW_WAYPOINT BUILDING UPGRADE DOWNGRADE NO_MONEY SPOT_TAKEN BUILDING_COLLISION STRUCTURE_TO_CLOSE MAP_EDGE ROAD_COLLISION SELECT_BUILD_SPOT BUILD_ON_PATH DRAGGABLE
var RTSGameStrings__sinit int64 = 0
var RTSGameStrings__sv_instance int64 = 0
func RTSGameStrings__sget_instance() int64 {
    RTSGameStrings__clinit()
    return RTSGameStrings__sv_instance
    return 0
}
func RTSGameStrings__sset_instance(v int64) int64 {
    RTSGameStrings__clinit()
    RTSGameStrings__sv_instance = v
    return v
    return 0
}
func RTSGameStrings__clinit() int64 {
    if (RTSGameStrings__sinit != 0) {
        return 0
    }
    RTSGameStrings__sinit = 1
    Object__clinit()
    RTSGameStrings__sv_instance = RTSGameStrings__new_0()
    return 0
    return 0
}
func RTSGameStrings__initFields(this int64) int64 {
    RTSGameStrings__uset_DRAG_TO_SPOT(this, jr_literal(&jls_320798a0d62f, "Please Drag"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_NOT_YOURS(this, jr_literal(&jls_d2f2fa7d7112, "Not Yours"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_NEW_UNIT(this, jr_literal(&jls_c3e10bdc7776, "New Unit"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_NEW_WAYPOINT(this, jr_literal(&jls_9a0f87eb85ce, "New Waypoint"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_BUILDING(this, jr_literal(&jls_13a78696bee5, "Building"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_UPGRADE(this, jr_literal(&jls_7de55c752ad8, "Upgrading"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_DOWNGRADE(this, jr_literal(&jls_2557f2ecab70, "Downgrading"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_NO_MONEY(this, jr_literal(&jls_af4d7f396dba, "Not Enough Money"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_SPOT_TAKEN(this, jr_literal(&jls_2a4323990f0f, "Spot Taken"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_BUILDING_COLLISION(this, jr_literal(&jls_96e324fa2503, "Building Collision"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_STRUCTURE_TO_CLOSE(this, jr_literal(&jls_7674752b993e, "Building To Close"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_MAP_EDGE(this, jr_literal(&jls_f51722cf32f5, "Map Edge"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_ROAD_COLLISION(this, jr_literal(&jls_3ca079564f6f, "Road Collision"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_SELECT_BUILD_SPOT(this, jr_literal(&jls_b434cd7cabf3, "Select Build Spot"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_BUILD_ON_PATH(this, jr_literal(&jls_62280fd99f10, "Not On Path"))
    if (jexc != 0) {
        return 0
    }
    RTSGameStrings__uset_DRAGGABLE(this, jr_literal(&jls_fea6241e2d0e, "Draggable"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSGameStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RTSGameStrings__initFields(this)
    return 0
}
func RTSGameStrings__new_0() int64 {
    RTSGameStrings__clinit()
    var this int64 = jnew(jcid_RTSGameStrings, jsize_RTSGameStrings)
    _ = this
    RTSGameStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSGameStrings__s_getInstance_0() int64 {
    RTSGameStrings__clinit()
        return RTSGameStrings__sget_instance()
    return 0
    return 0
}
var jls_320798a0d62f int64 = 0
var jls_d2f2fa7d7112 int64 = 0
var jls_c3e10bdc7776 int64 = 0
var jls_9a0f87eb85ce int64 = 0
var jls_13a78696bee5 int64 = 0
var jls_7de55c752ad8 int64 = 0
var jls_2557f2ecab70 int64 = 0
var jls_af4d7f396dba int64 = 0
var jls_2a4323990f0f int64 = 0
var jls_96e324fa2503 int64 = 0
var jls_7674752b993e int64 = 0
var jls_f51722cf32f5 int64 = 0
var jls_3ca079564f6f int64 = 0
var jls_b434cd7cabf3 int64 = 0
var jls_62280fd99f10 int64 = 0
var jls_fea6241e2d0e int64 = 0

