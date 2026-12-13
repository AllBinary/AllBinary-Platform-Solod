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
// jpackage org.allbinary.game.combat.destroy.event

// jclass DestroyEventCircularStaticPool extends Object
// jfield DestroyEventCircularStaticPool EVENT_POOL
var DestroyEventCircularStaticPool__sinit int64 = 0
var DestroyEventCircularStaticPool__sv_instance int64 = 0
func DestroyEventCircularStaticPool__sget_instance() int64 {
    DestroyEventCircularStaticPool__clinit()
    return DestroyEventCircularStaticPool__sv_instance
    return 0
}
func DestroyEventCircularStaticPool__sset_instance(v int64) int64 {
    DestroyEventCircularStaticPool__clinit()
    DestroyEventCircularStaticPool__sv_instance = v
    return v
    return 0
}
func DestroyEventCircularStaticPool__clinit() int64 {
    if (DestroyEventCircularStaticPool__sinit != 0) {
        return 0
    }
    DestroyEventCircularStaticPool__sinit = 1
    Object__clinit()
    DestroyEventCircularStaticPool__sv_instance = DestroyEventCircularStaticPool__new_0()
    return 0
    return 0
}
func DestroyEventCircularStaticPool__initFields(this int64) int64 {
    DestroyEventCircularStaticPool__uset_EVENT_POOL(this, AllBinaryEventCircularPool__new_1(20))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DestroyEventCircularStaticPool__s_getInstance_0() int64 {
    DestroyEventCircularStaticPool__clinit()
        return DestroyEventCircularStaticPool__sget_instance()
    return 0
    return 0
}
func DestroyEventCircularStaticPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DestroyEventCircularStaticPool__initFields(this)
    return 0
    return 0
}
func DestroyEventCircularStaticPool__new_0() int64 {
    DestroyEventCircularStaticPool__clinit()
    var this int64 = jnew(jcid_DestroyEventCircularStaticPool, jsize_DestroyEventCircularStaticPool)
    _ = this
    DestroyEventCircularStaticPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DestroyEventCircularStaticPool__m_init_1__pO(this int64, p_combatGameCanvas int64) int64 {
    var l_combatGameCanvas int64 = p_combatGameCanvas
    _ = l_combatGameCanvas
        jm_initAllBinaryEventCircularPool_1__hO__xDestroyEventFactory(DestroyEventCircularStaticPool__uget_EVENT_POOL(this), DestroyEventFactory__new_1(l_combatGameCanvas))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DestroyEventCircularStaticPool__m_getInstanceForLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        var l_destroyedEvent int64 = jm_getNextInstance_0(DestroyEventCircularStaticPool__uget_EVENT_POOL(this))
        _ = l_destroyedEvent
        if (jexc != 0) {
    return 0
    }
        jm_setLayerInterfaceForCircularStaticPool_1__hO__xAllBinaryLayer(l_destroyedEvent, l_layerInterface)
        if (jexc != 0) {
    return 0
    }
        return l_destroyedEvent
    return 0
    return 0
}

