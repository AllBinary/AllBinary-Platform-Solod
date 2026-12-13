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
// jpackage org.allbinary.ai

// jclass OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer extends LayerProcessor
var OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__sinit int64 = 0
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__clinit() int64 {
    if (OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__sinit != 0) {
        return 0
    }
    OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__sinit = 1
    LayerProcessor__clinit()
    return 0
    return 0
}
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__init_0(this int64) int64 {
        LayerProcessor__init_1(this, OptimizedArtificialIntelligenceLayerManager__new_0())
        if (jexc != 0) {
    return 0
    }
        OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__initFields(this)
    return 0
    return 0
}
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__new_0() int64 {
    OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__clinit()
    var this int64 = jnew(jcid_OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer, jsize_OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer)
    _ = this
    OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_index int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        var l_artificialIntelligenceCompositeInterface int64 = l_layerInterface
        _ = l_artificialIntelligenceCompositeInterface
        jm_processAI_1__hO__xAllBinaryLayerManager(jm_getArtificialIntelligenceInterface_0(l_artificialIntelligenceCompositeInterface), l_allBinaryLayerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OptimizedArtificialIntelligenceLayerProcessorForCollidableLayer__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jm_implmentsArtificialIntelligenceCompositeInterface_0(l_layerInterface)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}

