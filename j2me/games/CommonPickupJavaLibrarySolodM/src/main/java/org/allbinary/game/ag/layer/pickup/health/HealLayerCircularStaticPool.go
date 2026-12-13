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
// jpackage org.allbinary.game.ag.layer.pickup.health

// jclass HealLayerCircularStaticPool extends AllBinaryLayerCircularPool
var HealLayerCircularStaticPool__sinit int64 = 0
func HealLayerCircularStaticPool__clinit() int64 {
    if (HealLayerCircularStaticPool__sinit != 0) {
        return 0
    }
    HealLayerCircularStaticPool__sinit = 1
    AllBinaryLayerCircularPool__clinit()
    return 0
    return 0
}
func HealLayerCircularStaticPool__initFields(this int64) int64 {
    return 0
    return 0
}
func HealLayerCircularStaticPool__init_2(this int64, p_allbinaryLayerFactoryInterface int64, p_total int64) int64 {
    var l_allbinaryLayerFactoryInterface int64 = p_allbinaryLayerFactoryInterface
    _ = l_allbinaryLayerFactoryInterface
    var l_total int64 = p_total
    _ = l_total
    AllBinaryLayerCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HealLayerCircularStaticPool__initFields(this)
        AllBinaryLayerCircularPool__m_initAllBinaryLayerCircularPool_2__hOI__xAllBinaryLayerFactoryInterface_int(this, l_allbinaryLayerFactoryInterface, l_total)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HealLayerCircularStaticPool__new_2(p_allbinaryLayerFactoryInterface int64, p_total int64) int64 {
    HealLayerCircularStaticPool__clinit()
    var this int64 = jnew(jcid_HealLayerCircularStaticPool, jsize_HealLayerCircularStaticPool)
    _ = this
    HealLayerCircularStaticPool__init_2(this, p_allbinaryLayerFactoryInterface, p_total)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HealLayerCircularStaticPool__m_visit_1__pO(this int64, p_sourceLayerInterface int64) int64 {
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
        var l_healLayer int64 = jm_getNextInstance_0(this)
        _ = l_healLayer
        if (jexc != 0) {
    return 0
    }
        var l_healthInterfaceCompositeInterface int64 = l_sourceLayerInterface
        _ = l_healthInterfaceCompositeInterface
        var l_healthInterface int64 = jm_getHealthInterface_0(l_healthInterfaceCompositeInterface)
        _ = l_healthInterface
        if (jexc != 0) {
    return 0
    }
        jm_visit_1__hO__xHealthInterface(l_healLayer, l_healthInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

