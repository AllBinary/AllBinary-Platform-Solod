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
// jpackage org.allbinary.game.collision.layer

// jclass CollidableInterfaceLayerProcessor extends LayerProcessor
var CollidableInterfaceLayerProcessor__sinit int64 = 0
func CollidableInterfaceLayerProcessor__clinit() int64 {
    if (CollidableInterfaceLayerProcessor__sinit != 0) {
        return 0
    }
    CollidableInterfaceLayerProcessor__sinit = 1
    LayerProcessor__clinit()
    return 0
    return 0
}
func CollidableInterfaceLayerProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func CollidableInterfaceLayerProcessor__init_0(this int64) int64 {
        LayerProcessor__init_1(this, CollidableInterfaceLayerManager__new_0())
        if (jexc != 0) {
    return 0
    }
        CollidableInterfaceLayerProcessor__initFields(this)
    return 0
    return 0
}
func CollidableInterfaceLayerProcessor__new_0() int64 {
    CollidableInterfaceLayerProcessor__clinit()
    var this int64 = jnew(jcid_CollidableInterfaceLayerProcessor, jsize_CollidableInterfaceLayerProcessor)
    _ = this
    CollidableInterfaceLayerProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableInterfaceLayerProcessor__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_index int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        var l_collidableInterfaceCompositeInterface int64 = l_layerInterface
        _ = l_collidableInterfaceCompositeInterface
        if jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface), l_collidableInterfaceCompositeInterface)) {
            jm_process_3__hUOI(AllBinaryCollisionManager__s_getInstance_0(), jm_getLayerManager_0(this), l_collidableInterfaceCompositeInterface, l_index)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CollidableInterfaceLayerProcessor__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jm_implmentsCollidableInterface_0(l_layerInterface)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}

