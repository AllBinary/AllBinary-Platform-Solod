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
// jpackage org.allbinary.layer

// jclass LayerProcessor extends Object implements LayerProcessorInterface
// jfield LayerProcessor commonStrings layerManager
var LayerProcessor__sinit int64 = 0
func LayerProcessor__clinit() int64 {
    if (LayerProcessor__sinit != 0) {
        return 0
    }
    LayerProcessor__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func LayerProcessor__initFields(this int64) int64 {
    LayerProcessor__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerProcessor__init_1(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerProcessor__initFields(this)
        LayerProcessor__uset_layerManager(this, l_layerManager)
    return 0
    return 0
}
func LayerProcessor__new_1(p_layerManager int64) int64 {
    LayerProcessor__clinit()
    var this int64 = jnew(jcid_LayerProcessor, jsize_LayerProcessor)
    _ = this
    LayerProcessor__init_1(this, p_layerManager)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerProcessor__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_index int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(LayerProcessor__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerProcessor__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(LayerProcessor__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerProcessor__m_getLayerManager_0(this int64) int64 {
        return LayerProcessor__uget_layerManager(this)
    return 0
    return 0
}
func LayerProcessor__m_process_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        var l_layerManager int64 = jm_getLayerManager_0(this)
        _ = l_layerManager
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_getSize_0(l_layerManager)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69925 bool = true
_ = jfirst_N69925
            for {
                if (!jfirst_N69925) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69925 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_processAt_3__hOOI__xAllBinaryLayerManager_AllBinaryLayer_int(this, l_allBinaryLayerManager, jm_getLayerAt_1__hI(l_layerManager, l_index), l_index)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

