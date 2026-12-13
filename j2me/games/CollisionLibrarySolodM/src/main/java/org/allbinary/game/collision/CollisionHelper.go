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

// jclass CollisionHelper extends Object
// jfield CollisionHelper sourceLayerInterface
var CollisionHelper__sinit int64 = 0
func CollisionHelper__clinit() int64 {
    if (CollisionHelper__sinit != 0) {
        return 0
    }
    CollisionHelper__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CollisionHelper__initFields(this int64) int64 {
    return 0
    return 0
}
func CollisionHelper__init_1(this int64, p_sourceLayerInterface int64) int64 {
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CollisionHelper__initFields(this)
        CollisionHelper__uset_sourceLayerInterface(this, l_sourceLayerInterface)
    return 0
    return 0
}
func CollisionHelper__new_1(p_sourceLayerInterface int64) int64 {
    CollisionHelper__clinit()
    var this int64 = jnew(jcid_CollisionHelper, jsize_CollisionHelper)
    _ = this
    CollisionHelper__init_1(this, p_sourceLayerInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollisionHelper__m_isCollidable_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        return 1
    return 0
    return 0
}
func CollisionHelper__m_getOwnerLayerInterface_0(this int64) int64 {
        return CollisionHelper__uget_sourceLayerInterface(this)
    return 0
    return 0
}
func CollisionHelper__m_setOwnerLayerInterface_1__pO(this int64, p_sourceLayerInterface int64) int64 {
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
        CollisionHelper__uset_sourceLayerInterface(this, l_sourceLayerInterface)
    return 0
    return 0
}

