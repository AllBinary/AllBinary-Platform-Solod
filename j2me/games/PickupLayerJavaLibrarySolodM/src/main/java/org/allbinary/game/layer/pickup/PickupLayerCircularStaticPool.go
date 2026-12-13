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

// jclass PickupLayerCircularStaticPool extends AllBinaryLayerCircularPool
var PickupLayerCircularStaticPool__sinit int64 = 0
var PickupLayerCircularStaticPool__sv_SINGLETON int64 = 0
func PickupLayerCircularStaticPool__sget_SINGLETON() int64 {
    PickupLayerCircularStaticPool__clinit()
    return PickupLayerCircularStaticPool__sv_SINGLETON
    return 0
}
func PickupLayerCircularStaticPool__sset_SINGLETON(v int64) int64 {
    PickupLayerCircularStaticPool__clinit()
    PickupLayerCircularStaticPool__sv_SINGLETON = v
    return v
    return 0
}
func PickupLayerCircularStaticPool__clinit() int64 {
    if (PickupLayerCircularStaticPool__sinit != 0) {
        return 0
    }
    PickupLayerCircularStaticPool__sinit = 1
    AllBinaryLayerCircularPool__clinit()
    PickupLayerCircularStaticPool__sv_SINGLETON = PickupLayerCircularStaticPool__new_0()
    return 0
    return 0
}
func PickupLayerCircularStaticPool__initFields(this int64) int64 {
    return 0
    return 0
}
func PickupLayerCircularStaticPool__init_0(this int64) int64 {
    AllBinaryLayerCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PickupLayerCircularStaticPool__initFields(this)
    return 0
    return 0
}
func PickupLayerCircularStaticPool__new_0() int64 {
    PickupLayerCircularStaticPool__clinit()
    var this int64 = jnew(jcid_PickupLayerCircularStaticPool, jsize_PickupLayerCircularStaticPool)
    _ = this
    PickupLayerCircularStaticPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PickupLayerCircularStaticPool__s_getInstance_0() int64 {
    PickupLayerCircularStaticPool__clinit()
        return PickupLayerCircularStaticPool__sget_SINGLETON()
    return 0
    return 0
}
func PickupLayerCircularStaticPool__m_getInstanceXYZ_4__pOIII(this int64, p_pickedUpLayerInterfaceFactoryInterface int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_pickedUpLayerInterfaceFactoryInterface int64 = p_pickedUpLayerInterfaceFactoryInterface
    _ = l_pickedUpLayerInterfaceFactoryInterface
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        var l_pickupLayer int64 = jm_getNextInstance_0(this)
        _ = l_pickupLayer
        if (jexc != 0) {
    return 0
    }
        jm_initXYZ_3__hIII(l_pickupLayer, l_x, l_y, l_z)
        if (jexc != 0) {
    return 0
    }
        jm_init_2__hOU(l_pickupLayer, l_pickedUpLayerInterfaceFactoryInterface, jm_getAnimationInterface_0(l_pickedUpLayerInterfaceFactoryInterface))
        if (jexc != 0) {
    return 0
    }
        return l_pickupLayer
    return 0
    return 0
}

