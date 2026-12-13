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

// jclass WaypointInfoHudPaintableSingleton extends Object
var WaypointInfoHudPaintableSingleton__sinit int64 = 0
var WaypointInfoHudPaintableSingleton__sv_instance int64 = 0
func WaypointInfoHudPaintableSingleton__sget_instance() int64 {
    WaypointInfoHudPaintableSingleton__clinit()
    return WaypointInfoHudPaintableSingleton__sv_instance
    return 0
}
func WaypointInfoHudPaintableSingleton__sset_instance(v int64) int64 {
    WaypointInfoHudPaintableSingleton__clinit()
    WaypointInfoHudPaintableSingleton__sv_instance = v
    return v
    return 0
}
func WaypointInfoHudPaintableSingleton__clinit() int64 {
    if (WaypointInfoHudPaintableSingleton__sinit != 0) {
        return 0
    }
    WaypointInfoHudPaintableSingleton__sinit = 1
    Object__clinit()
    WaypointInfoHudPaintableSingleton__sv_instance = WaypointInfoHudPaintable__new_0()
    return 0
    return 0
}
func WaypointInfoHudPaintableSingleton__initFields(this int64) int64 {
    return 0
    return 0
}
func WaypointInfoHudPaintableSingleton__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WaypointInfoHudPaintableSingleton__initFields(this)
    return 0
}
func WaypointInfoHudPaintableSingleton__new_0() int64 {
    WaypointInfoHudPaintableSingleton__clinit()
    var this int64 = jnew(jcid_WaypointInfoHudPaintableSingleton, jsize_WaypointInfoHudPaintableSingleton)
    _ = this
    WaypointInfoHudPaintableSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointInfoHudPaintableSingleton__s_getInstance_0() int64 {
    WaypointInfoHudPaintableSingleton__clinit()
        return WaypointInfoHudPaintableSingleton__sget_instance()
    return 0
    return 0
}

