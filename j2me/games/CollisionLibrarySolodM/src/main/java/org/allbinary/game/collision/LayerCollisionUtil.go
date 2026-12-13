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

// jclass LayerCollisionUtil extends Object
// jfield LayerCollisionUtil collisionProcessor
var LayerCollisionUtil__sinit int64 = 0
var LayerCollisionUtil__sv_instance int64 = 0
func LayerCollisionUtil__sget_instance() int64 {
    LayerCollisionUtil__clinit()
    return LayerCollisionUtil__sv_instance
    return 0
}
func LayerCollisionUtil__sset_instance(v int64) int64 {
    LayerCollisionUtil__clinit()
    LayerCollisionUtil__sv_instance = v
    return v
    return 0
}
func LayerCollisionUtil__clinit() int64 {
    if (LayerCollisionUtil__sinit != 0) {
        return 0
    }
    LayerCollisionUtil__sinit = 1
    Object__clinit()
    LayerCollisionUtil__sv_instance = LayerCollisionUtil__new_0()
    return 0
    return 0
}
func LayerCollisionUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func LayerCollisionUtil__s_getInstance_0() int64 {
    LayerCollisionUtil__clinit()
        return LayerCollisionUtil__sget_instance()
    return 0
    return 0
}
func LayerCollisionUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerCollisionUtil__initFields(this)
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_gameFeatureFactory int64 = GameFeatureFactory__s_getInstance_0()
        _ = l_gameFeatureFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jm_isAnyThreed_0(OpenGLFeatureUtil__s_getInstance_0())) && jt(jnot(jm_isFeature_1__hU(l_features, jgetf_COLLISIONS_FORCED_TWO_DIMENSIONAL(l_gameFeatureFactory)))))) {
            LayerCollisionUtil__uset_collisionProcessor(this, CollisionThreedProcessor__new_0())
            if (jexc != 0) {
    return 0
    }
        } else {
            LayerCollisionUtil__uset_collisionProcessor(this, Collision2DProcessor__new_0())
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerCollisionUtil__new_0() int64 {
    LayerCollisionUtil__clinit()
    var this int64 = jnew(jcid_LayerCollisionUtil, jsize_LayerCollisionUtil)
    _ = this
    LayerCollisionUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerCollisionUtil__m_isCollision_2__pOO(this int64, p_myLayer int64, p_myLayer2 int64) int64 {
    var l_myLayer int64 = p_myLayer
    _ = l_myLayer
    var l_myLayer2 int64 = p_myLayer2
    _ = l_myLayer2
        return jm_isCollision_2__hOO__xAllBinaryLayer_AllBinaryLayer(LayerCollisionUtil__uget_collisionProcessor(this), l_myLayer, l_myLayer2)
    return 0
    return 0
}

