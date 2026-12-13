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

// jclass BasicLayerProcessor extends Object
// jfield BasicLayerProcessor logUtil list
var BasicLayerProcessor__sinit int64 = 0
var BasicLayerProcessor__sv_NULL_LAYER_PROCESSOR int64 = 0
func BasicLayerProcessor__sget_NULL_LAYER_PROCESSOR() int64 {
    BasicLayerProcessor__clinit()
    return BasicLayerProcessor__sv_NULL_LAYER_PROCESSOR
    return 0
}
func BasicLayerProcessor__sset_NULL_LAYER_PROCESSOR(v int64) int64 {
    BasicLayerProcessor__clinit()
    BasicLayerProcessor__sv_NULL_LAYER_PROCESSOR = v
    return v
    return 0
}
func BasicLayerProcessor__clinit() int64 {
    if (BasicLayerProcessor__sinit != 0) {
        return 0
    }
    BasicLayerProcessor__sinit = 1
    Object__clinit()
    BasicLayerProcessor__sv_NULL_LAYER_PROCESSOR = BasicLayerProcessor__new_0()
    return 0
    return 0
}
func BasicLayerProcessor__initFields(this int64) int64 {
    BasicLayerProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicLayerProcessor__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicLayerProcessor__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicLayerProcessor__initFields(this)
    return 0
    return 0
}
func BasicLayerProcessor__new_0() int64 {
    BasicLayerProcessor__clinit()
    var this int64 = jnew(jcid_BasicLayerProcessor, jsize_BasicLayerProcessor)
    _ = this
    BasicLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicLayerProcessor__m_add_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jnot(jm_contains_1__hO__xAllBinaryLayer(BasicLayerProcessor__uget_list(this), l_layerInterface))) {
            jm_add_1__hO__xAllBinaryLayer(BasicLayerProcessor__uget_list(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicLayerProcessor__m_process_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicLayerProcessor__m_getList_0(this int64) int64 {
        return BasicLayerProcessor__uget_list(this)
    return 0
    return 0
}

