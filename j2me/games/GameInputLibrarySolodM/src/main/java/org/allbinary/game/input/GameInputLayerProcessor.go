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

// jclass GameInputLayerProcessor extends LayerProcessor
var GameInputLayerProcessor__sinit int64 = 0
func GameInputLayerProcessor__clinit() int64 {
    if (GameInputLayerProcessor__sinit != 0) {
        return 0
    }
    GameInputLayerProcessor__sinit = 1
    LayerProcessor__clinit()
    return 0
    return 0
}
func GameInputLayerProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func GameInputLayerProcessor__init_0(this int64) int64 {
        LayerProcessor__init_1(this, GameInputLayerManager__new_0())
        if (jexc != 0) {
    return 0
    }
        GameInputLayerProcessor__initFields(this)
    return 0
    return 0
}
func GameInputLayerProcessor__new_0() int64 {
    GameInputLayerProcessor__clinit()
    var this int64 = jnew(jcid_GameInputLayerProcessor, jsize_GameInputLayerProcessor)
    _ = this
    GameInputLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputLayerProcessor__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_index int64) int64 {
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
func GameInputLayerProcessor__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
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

