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
// jpackage org.allbinary.game.combat.destroy

// jclass DestroyedLayerProcessor extends BasicLayerProcessor
var DestroyedLayerProcessor__sinit int64 = 0
var DestroyedLayerProcessor__sv_DESTROYED_LAYER_PROCESSOR int64 = 0
func DestroyedLayerProcessor__sget_DESTROYED_LAYER_PROCESSOR() int64 {
    DestroyedLayerProcessor__clinit()
    return DestroyedLayerProcessor__sv_DESTROYED_LAYER_PROCESSOR
    return 0
}
func DestroyedLayerProcessor__sset_DESTROYED_LAYER_PROCESSOR(v int64) int64 {
    DestroyedLayerProcessor__clinit()
    DestroyedLayerProcessor__sv_DESTROYED_LAYER_PROCESSOR = v
    return v
    return 0
}
func DestroyedLayerProcessor__clinit() int64 {
    if (DestroyedLayerProcessor__sinit != 0) {
        return 0
    }
    DestroyedLayerProcessor__sinit = 1
    BasicLayerProcessor__clinit()
    DestroyedLayerProcessor__sv_DESTROYED_LAYER_PROCESSOR = BasicLayerProcessor__sget_NULL_LAYER_PROCESSOR()
    return 0
    return 0
}
func DestroyedLayerProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func DestroyedLayerProcessor__init_0(this int64) int64 {
    BasicLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DestroyedLayerProcessor__initFields(this)
    return 0
    return 0
}
func DestroyedLayerProcessor__new_0() int64 {
    DestroyedLayerProcessor__clinit()
    var this int64 = jnew(jcid_DestroyedLayerProcessor, jsize_DestroyedLayerProcessor)
    _ = this
    DestroyedLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DestroyedLayerProcessor__s_init_0() int64 {
    DestroyedLayerProcessor__clinit()
        DestroyedLayerProcessor__sset_DESTROYED_LAYER_PROCESSOR(DestroyedLayerProcessor__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DestroyedLayerProcessor__s_getInstance_0() int64 {
    DestroyedLayerProcessor__clinit()
        return DestroyedLayerProcessor__sget_DESTROYED_LAYER_PROCESSOR()
    return 0
    return 0
}
func DestroyedLayerProcessor__m_process_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        var l_list int64 = jm_getList_0(this)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_destroyedEventHandler int64 = DestroyedEventHandler__s_getInstance_0()
        _ = l_destroyedEventHandler
        if (jexc != 0) {
    return 0
    }
        var l_destroyEventCircularStaticPool int64 = DestroyEventCircularStaticPool__s_getInstance_0()
        _ = l_destroyEventCircularStaticPool
        if (jexc != 0) {
    return 0
    }
        var l_destroyedEvent int64 = 0
        _ = l_destroyedEvent
        var l_layerInterface int64 = 0
        _ = l_layerInterface
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N74061 bool = true
_ = jfirst_N74061
            for {
                if (!jfirst_N74061) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N74061 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_layerInterfaceCanBeNull int64 = jr_aget(jgetf_objectArray(l_list), l_index)
            _ = l_layerInterfaceCanBeNull
            if (jexc != 0) {
    break
    }
            if jt(jb(l_layerInterfaceCanBeNull != 0)) {
                l_layerInterface = l_layerInterfaceCanBeNull
                jm_remove_1__hO__xAllBinaryLayer(l_allBinaryLayerManager, l_layerInterface)
                if (jexc != 0) {
    break
    }
                l_destroyedEvent = jm_getInstanceForLayer_1__hO__xAllBinaryLayer(l_destroyEventCircularStaticPool, l_layerInterface)
                if (jexc != 0) {
    break
    }
                jm_fireEvent_1__hO__xDestroyedEvent(l_destroyedEventHandler, l_destroyedEvent)
                if (jexc != 0) {
    break
    }
            } else {
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(l_list)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

