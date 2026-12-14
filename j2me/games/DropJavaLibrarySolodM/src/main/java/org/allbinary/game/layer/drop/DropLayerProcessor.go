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
// jpackage org.allbinary.game.layer.drop

// jclass DropLayerProcessor extends BasicLayerProcessor
var DropLayerProcessor__sinit int64 = 0
var DropLayerProcessor__sv_LAYER_PROCESSOR int64 = 0
func DropLayerProcessor__sget_LAYER_PROCESSOR() int64 {
    DropLayerProcessor__clinit()
    return DropLayerProcessor__sv_LAYER_PROCESSOR
    return 0
}
func DropLayerProcessor__sset_LAYER_PROCESSOR(v int64) int64 {
    DropLayerProcessor__clinit()
    DropLayerProcessor__sv_LAYER_PROCESSOR = v
    return v
    return 0
}
func DropLayerProcessor__clinit() int64 {
    if (DropLayerProcessor__sinit != 0) {
        return 0
    }
    DropLayerProcessor__sinit = 1
    BasicLayerProcessor__clinit()
    DropLayerProcessor__sv_LAYER_PROCESSOR = DropLayerProcessor__new_0()
    return 0
    return 0
}
func DropLayerProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func DropLayerProcessor__init_0(this int64) int64 {
    BasicLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DropLayerProcessor__initFields(this)
    return 0
    return 0
}
func DropLayerProcessor__new_0() int64 {
    DropLayerProcessor__clinit()
    var this int64 = jnew(jcid_DropLayerProcessor, jsize_DropLayerProcessor)
    _ = this
    DropLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DropLayerProcessor__s_getInstance_0() int64 {
    DropLayerProcessor__clinit()
        return DropLayerProcessor__sget_LAYER_PROCESSOR()
    return 0
    return 0
}
func DropLayerProcessor__m_process_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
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
        var l_layerInterface int64 = 0
        _ = l_layerInterface
        var l_dropLayerInterface int64 = 0
        _ = l_dropLayerInterface
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72019 bool = true
_ = jfirst_N72019
            for {
                if (!jfirst_N72019) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72019 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_layerInterface = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            l_dropLayerInterface = l_layerInterface
            l_layerInterface = jm_getDroppedLayer_0(l_dropLayerInterface)
            if (jexc != 0) {
    break
    }
            jm_append_1__hO__xAllBinaryLayer(l_allBinaryLayerManager, l_layerInterface)
            if (jexc != 0) {
    break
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

