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
// jpackage org.allbinary.game.input

// jclass OptimizedGameInputLayerProcessorForCollidableLayer extends LayerProcessor
var OptimizedGameInputLayerProcessorForCollidableLayer__sinit int64 = 0
func OptimizedGameInputLayerProcessorForCollidableLayer__clinit() int64 {
    if (OptimizedGameInputLayerProcessorForCollidableLayer__sinit != 0) {
        return 0
    }
    OptimizedGameInputLayerProcessorForCollidableLayer__sinit = 1
    LayerProcessor__clinit()
    return 0
    return 0
}
func OptimizedGameInputLayerProcessorForCollidableLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func OptimizedGameInputLayerProcessorForCollidableLayer__init_0(this int64) int64 {
        LayerProcessor__init_1(this, OptimizedGameInputLayerManager__new_0())
        if (jexc != 0) {
    return 0
    }
        OptimizedGameInputLayerProcessorForCollidableLayer__initFields(this)
    return 0
    return 0
}
func OptimizedGameInputLayerProcessorForCollidableLayer__new_0() int64 {
    OptimizedGameInputLayerProcessorForCollidableLayer__clinit()
    var this int64 = jnew(jcid_OptimizedGameInputLayerProcessorForCollidableLayer, jsize_OptimizedGameInputLayerProcessorForCollidableLayer)
    _ = this
    OptimizedGameInputLayerProcessorForCollidableLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OptimizedGameInputLayerProcessorForCollidableLayer__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_index int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        var l_gameInputInterface int64 = l_layerInterface
        _ = l_gameInputInterface
        jm_processInput_1__hO__xAllBinaryLayerManager(l_gameInputInterface, l_allBinaryLayerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OptimizedGameInputLayerProcessorForCollidableLayer__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jm_implmentsGameInputInterface_0(l_layerInterface)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}

