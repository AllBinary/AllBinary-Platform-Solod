// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
//  
// By agreeing to this license you and any business entity you represent are 
// legally bound to the AllBinary Open License Version 1 legal agreement. 
//  
// You may obtain the AllBinary Open License Version 1 legal agreement from 
// AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
//  
// Created By: Travis Berthelot  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.layer

// jclass AdvancedRTSLayerUtil extends Object
var AdvancedRTSLayerUtil__sinit int64 = 0
var AdvancedRTSLayerUtil__sv_instance int64 = 0
func AdvancedRTSLayerUtil__sget_instance() int64 {
    AdvancedRTSLayerUtil__clinit()
    return AdvancedRTSLayerUtil__sv_instance
    return 0
}
func AdvancedRTSLayerUtil__sset_instance(v int64) int64 {
    AdvancedRTSLayerUtil__clinit()
    AdvancedRTSLayerUtil__sv_instance = v
    return v
    return 0
}
func AdvancedRTSLayerUtil__clinit() int64 {
    if (AdvancedRTSLayerUtil__sinit != 0) {
        return 0
    }
    AdvancedRTSLayerUtil__sinit = 1
    Object__clinit()
    AdvancedRTSLayerUtil__sv_instance = AdvancedRTSLayerUtil__new_0()
    return 0
    return 0
}
func AdvancedRTSLayerUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func AdvancedRTSLayerUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AdvancedRTSLayerUtil__initFields(this)
    return 0
}
func AdvancedRTSLayerUtil__new_0() int64 {
    AdvancedRTSLayerUtil__clinit()
    var this int64 = jnew(jcid_AdvancedRTSLayerUtil, jsize_AdvancedRTSLayerUtil)
    _ = this
    AdvancedRTSLayerUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdvancedRTSLayerUtil__s_getInstance_0() int64 {
    AdvancedRTSLayerUtil__clinit()
        return AdvancedRTSLayerUtil__sget_instance()
    return 0
    return 0
}
func AdvancedRTSLayerUtil__m_createFakeRTSLayerHashtable_1__pO(this int64, p_baseRaceTrackGeographicMap int64) int64 {
    var l_baseRaceTrackGeographicMap int64 = p_baseRaceTrackGeographicMap
    _ = l_baseRaceTrackGeographicMap
        var l_hashtable int64 = jm_createFakeRTSLayerHashtable_1__hO__xBaseRaceTrackGeographicMap(RTSLayerUtil__s_getInstance_0(), l_baseRaceTrackGeographicMap)
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hUU(l_hashtable, WorkWaypoint__sget_ID(), jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 50))
        if (jexc != 0) {
    return 0
    }
        return l_hashtable
    return 0
    return 0
}

