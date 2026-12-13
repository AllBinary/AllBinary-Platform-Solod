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
// jpackage org.allbinary.media.graphics.geography.map.racetrack.drop

// jclass RaceTrackAdjacentDropLayerFactory extends Object
// jfield RaceTrackAdjacentDropLayerFactory list basicArrayListUtil
var RaceTrackAdjacentDropLayerFactory__sinit int64 = 0
var RaceTrackAdjacentDropLayerFactory__sv_DROP_LAYER_FACTORY int64 = 0
func RaceTrackAdjacentDropLayerFactory__sget_DROP_LAYER_FACTORY() int64 {
    RaceTrackAdjacentDropLayerFactory__clinit()
    return RaceTrackAdjacentDropLayerFactory__sv_DROP_LAYER_FACTORY
    return 0
}
func RaceTrackAdjacentDropLayerFactory__sset_DROP_LAYER_FACTORY(v int64) int64 {
    RaceTrackAdjacentDropLayerFactory__clinit()
    RaceTrackAdjacentDropLayerFactory__sv_DROP_LAYER_FACTORY = v
    return v
    return 0
}
func RaceTrackAdjacentDropLayerFactory__clinit() int64 {
    if (RaceTrackAdjacentDropLayerFactory__sinit != 0) {
        return 0
    }
    RaceTrackAdjacentDropLayerFactory__sinit = 1
    Object__clinit()
    RaceTrackAdjacentDropLayerFactory__sv_DROP_LAYER_FACTORY = RaceTrackAdjacentDropLayerFactory__new_0()
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__initFields(this int64) int64 {
    RaceTrackAdjacentDropLayerFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    RaceTrackAdjacentDropLayerFactory__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RaceTrackAdjacentDropLayerFactory__initFields(this)
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__new_0() int64 {
    RaceTrackAdjacentDropLayerFactory__clinit()
    var this int64 = jnew(jcid_RaceTrackAdjacentDropLayerFactory, jsize_RaceTrackAdjacentDropLayerFactory)
    _ = this
    RaceTrackAdjacentDropLayerFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackAdjacentDropLayerFactory__m_clear_0(this int64) int64 {
        jm_clear_0(RaceTrackAdjacentDropLayerFactory__uget_list(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__s_getInstance_0() int64 {
    RaceTrackAdjacentDropLayerFactory__clinit()
        return RaceTrackAdjacentDropLayerFactory__sget_DROP_LAYER_FACTORY()
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__m_getSize_0(this int64) int64 {
        return jm_size_0(RaceTrackAdjacentDropLayerFactory__uget_list(this))
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__m_getRandomInstance_0(this int64) int64 {
        return jm_getRandom_1__hO(RaceTrackAdjacentDropLayerFactory__uget_basicArrayListUtil(this), RaceTrackAdjacentDropLayerFactory__uget_list(this))
    return 0
    return 0
}
func RaceTrackAdjacentDropLayerFactory__m_add_1__pO(this int64, p_layerInterfaceFactoryInterface int64) int64 {
    var l_layerInterfaceFactoryInterface int64 = p_layerInterfaceFactoryInterface
    _ = l_layerInterfaceFactoryInterface
        jm_add_1__hO__xLayerInterfaceFactoryInterface(RaceTrackAdjacentDropLayerFactory__uget_list(this), l_layerInterfaceFactoryInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

