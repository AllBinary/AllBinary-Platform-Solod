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
// jpackage org.allbinary.game.collision

// jclass OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer extends LayerProcessor
var OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__sinit int64 = 0
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__clinit() int64 {
    if (OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__sinit != 0) {
        return 0
    }
    OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__sinit = 1
    LayerProcessor__clinit()
    return 0
    return 0
}
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__init_0(this int64) int64 {
        LayerProcessor__init_1(this, OptimizedAllBinaryCollisionLayerManager__new_0())
        if (jexc != 0) {
    return 0
    }
        OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__initFields(this)
    return 0
    return 0
}
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__new_0() int64 {
    OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__clinit()
    var this int64 = jnew(jcid_OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer, jsize_OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer)
    _ = this
    OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__m_processAt_3__pOOI(this int64, p_allBinaryLayerManager int64, p_layerInterface int64, p_startIndex int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_startIndex int64 = p_startIndex
    _ = l_startIndex
        var l_collidableInterfaceCompositeInterface int64 = l_layerInterface
        _ = l_collidableInterfaceCompositeInterface
        var l_collidableBase int64 = jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface)
        _ = l_collidableBase
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(l_collidableBase, l_collidableInterfaceCompositeInterface)) {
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
            var l_collidableInterfaceCompositeInterface2 int64 = 0
            _ = l_collidableInterfaceCompositeInterface2
            var l_collidableBase2 int64 = 0
            _ = l_collidableBase2
            {
                var l_index int64 = ji(l_startIndex + 1)
            _ = l_index
                var jfirst_N70584 bool = true
_ = jfirst_N70584
                for {
                    if (!jfirst_N70584) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N70584 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_collidableInterfaceCompositeInterface2 = jm_getLayerAt_1__hI(l_layerManager, l_index)
                if (jexc != 0) {
    break
    }
                l_collidableBase2 = jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface2)
                if (jexc != 0) {
    break
    }
                if jt(jb(jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(l_collidableBase2, l_collidableInterfaceCompositeInterface)) && jt(jm_isCollision_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(l_collidableBase, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface2)))) {
                    jm_collide_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(l_collidableBase, l_collidableInterfaceCompositeInterface, l_collidableInterfaceCompositeInterface2)
                    if (jexc != 0) {
    break
    }
                    jm_collide_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(l_collidableBase2, l_collidableInterfaceCompositeInterface2, l_collidableInterfaceCompositeInterface)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func OptimizedAllBinaryCollisionLayerProcessorForCollidableLayer__m_isProcessorLayer_1__pO(this int64, p_layerInterface int64) int64 {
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

