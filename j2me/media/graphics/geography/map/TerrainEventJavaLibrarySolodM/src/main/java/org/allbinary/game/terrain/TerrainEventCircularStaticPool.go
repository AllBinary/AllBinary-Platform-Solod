//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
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
// jpackage org.allbinary.game.terrain

// jclass TerrainEventCircularStaticPool extends Object
// jfield TerrainEventCircularStaticPool EVENT_POOL
var TerrainEventCircularStaticPool__sinit int64 = 0
var TerrainEventCircularStaticPool__sv_instance int64 = 0
func TerrainEventCircularStaticPool__sget_instance() int64 {
    TerrainEventCircularStaticPool__clinit()
    return TerrainEventCircularStaticPool__sv_instance
    return 0
}
func TerrainEventCircularStaticPool__sset_instance(v int64) int64 {
    TerrainEventCircularStaticPool__clinit()
    TerrainEventCircularStaticPool__sv_instance = v
    return v
    return 0
}
func TerrainEventCircularStaticPool__clinit() int64 {
    if (TerrainEventCircularStaticPool__sinit != 0) {
        return 0
    }
    TerrainEventCircularStaticPool__sinit = 1
    Object__clinit()
    TerrainEventCircularStaticPool__sv_instance = TerrainEventCircularStaticPool__new_0()
    return 0
    return 0
}
func TerrainEventCircularStaticPool__initFields(this int64) int64 {
    TerrainEventCircularStaticPool__uset_EVENT_POOL(this, AllBinaryEventCircularPool__new_1(20))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TerrainEventCircularStaticPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TerrainEventCircularStaticPool__initFields(this)
    return 0
}
func TerrainEventCircularStaticPool__new_0() int64 {
    TerrainEventCircularStaticPool__clinit()
    var this int64 = jnew(jcid_TerrainEventCircularStaticPool, jsize_TerrainEventCircularStaticPool)
    _ = this
    TerrainEventCircularStaticPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TerrainEventCircularStaticPool__s_getInstance_0() int64 {
    TerrainEventCircularStaticPool__clinit()
        return TerrainEventCircularStaticPool__sget_instance()
    return 0
    return 0
}
func TerrainEventCircularStaticPool__m_init_0(this int64) int64 {
        jm_initAllBinaryEventCircularPool_1__hO__xTerrainEventFactory(TerrainEventCircularStaticPool__uget_EVENT_POOL(this), TerrainEventFactory__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainEventCircularStaticPool__m_getNext_1__pO(this int64, p_basicTerrainInfo int64) int64 {
    var l_basicTerrainInfo int64 = p_basicTerrainInfo
    _ = l_basicTerrainInfo
        var l_trackingEvent int64 = jm_getNextInstance_0(TerrainEventCircularStaticPool__uget_EVENT_POOL(this))
        _ = l_trackingEvent
        if (jexc != 0) {
    return 0
    }
        jm_setBasicTerrainInfoForCircularStaticPool_1__hO__xBasicTerrainInfo(l_trackingEvent, l_basicTerrainInfo)
        if (jexc != 0) {
    return 0
    }
        return l_trackingEvent
    return 0
    return 0
}

