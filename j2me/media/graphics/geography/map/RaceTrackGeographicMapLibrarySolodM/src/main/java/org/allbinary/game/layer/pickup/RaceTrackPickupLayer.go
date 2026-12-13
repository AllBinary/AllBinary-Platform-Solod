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
// jpackage org.allbinary.game.layer.pickup

// jclass RaceTrackPickupLayer extends PickupLayer
// jfield RaceTrackPickupLayer viewPositionEventHandler
var RaceTrackPickupLayer__sinit int64 = 0
var RaceTrackPickupLayer__sv_NAME int64 = 0
func RaceTrackPickupLayer__sget_NAME() int64 {
    RaceTrackPickupLayer__clinit()
    return RaceTrackPickupLayer__sv_NAME
    return 0
}
func RaceTrackPickupLayer__sset_NAME(v int64) int64 {
    RaceTrackPickupLayer__clinit()
    RaceTrackPickupLayer__sv_NAME = v
    return v
    return 0
}
func RaceTrackPickupLayer__clinit() int64 {
    if (RaceTrackPickupLayer__sinit != 0) {
        return 0
    }
    RaceTrackPickupLayer__sinit = 1
    PickupLayer__clinit()
    RaceTrackPickupLayer__sv_NAME = jr_literal(&jls_823eb82ff40c, "RaceTrackPickupLayer")
    return 0
    return 0
}
func RaceTrackPickupLayer__initFields(this int64) int64 {
    RaceTrackPickupLayer__uset_viewPositionEventHandler(this, ViewPositionEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RaceTrackPickupLayer__init_0(this int64) int64 {
        PickupLayer__init_7(this, RaceTrackPickupLayer__uget_NAME(this), RemoteInfo__sget_REMOTE_INFO(), 0, CountedPickedUpLayerInterfaceFactory__sget_NULL_COUNTED_PICKUP_LAYER_FACTORY(), jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0), Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 0, 0), TileLayerPositionIntoViewPosition__new_0())
        if (jexc != 0) {
    return 0
    }
        RaceTrackPickupLayer__initFields(this)
    return 0
    return 0
}
func RaceTrackPickupLayer__new_0() int64 {
    RaceTrackPickupLayer__clinit()
    var this int64 = jnew(jcid_RaceTrackPickupLayer, jsize_RaceTrackPickupLayer)
    _ = this
    RaceTrackPickupLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackPickupLayer__m_setTiledLayer_1__pO(this int64, p_tiledLayer int64) int64 {
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
        var l_viewPosition int64 = jm_getViewPosition_0(this)
        _ = l_viewPosition
        if (jexc != 0) {
    return 0
    }
        jm_setTiledLayer_1__hO__xAllBinaryTiledLayer(l_viewPosition, l_tiledLayer)
        if (jexc != 0) {
    return 0
    }
        jm_addListener_1__hO__xAllBinaryLayer(RaceTrackPickupLayer__uget_viewPositionEventHandler(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackPickupLayer__m_setDestroyed_1__pZ(this int64, p_destroyed int64) int64 {
    var l_destroyed int64 = p_destroyed
    _ = l_destroyed
        PickupLayer__m_setDestroyed_1__hZ(this, l_destroyed)
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDestroyed_0(this)) {
            jm_removeListener_1__hO(RaceTrackPickupLayer__uget_viewPositionEventHandler(this), this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_823eb82ff40c int64 = 0

