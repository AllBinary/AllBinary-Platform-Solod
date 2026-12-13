// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass CollidableRTSBehavior extends CollidableDestroyableDamageableBehavior
var CollidableRTSBehavior__sinit int64 = 0
func CollidableRTSBehavior__clinit() int64 {
    if (CollidableRTSBehavior__sinit != 0) {
        return 0
    }
    CollidableRTSBehavior__sinit = 1
    CollidableDestroyableDamageableBehavior__clinit()
    return 0
    return 0
}
func CollidableRTSBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func CollidableRTSBehavior__init_1(this int64, p_collidable int64) int64 {
    var l_collidable int64 = p_collidable
    _ = l_collidable
        CollidableDestroyableDamageableBehavior__init_1(this, l_collidable)
        if (jexc != 0) {
    return 0
    }
        CollidableRTSBehavior__initFields(this)
    return 0
    return 0
}
func CollidableRTSBehavior__new_1(p_collidable int64) int64 {
    CollidableRTSBehavior__clinit()
    var this int64 = jnew(jcid_CollidableRTSBehavior, jsize_CollidableRTSBehavior)
    _ = this
    CollidableRTSBehavior__init_1(this, p_collidable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableRTSBehavior__m_isCollision_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_collisionTypeFactory int64 = CollisionTypeFactory__s_getInstance_0()
        _ = l_collisionTypeFactory
        if (jexc != 0) {
    return 0
    }
        var l_collisionType int64 = jm_getCollisionTypeWith_1__hO__xCollidableCompositeLayer(jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface), l_ownerLayer)
        _ = l_collisionType
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_collisionType == jgetf_PICKUP(l_collisionTypeFactory))) {
        } else if jt(jb(l_collisionType == jgetf_COLLISION(l_collisionTypeFactory))) {
            return CollidableDestroyableDamageableBehavior__m_isCollision_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collidableInterfaceCompositeInterface)
        } else {
            if jt(jb(jt(jb(jt(jb(jt(jb(jm_getX2_0(l_collidableInterfaceCompositeInterface) <= jm_getXP_0(l_ownerLayer))) || jt(jb(jm_getY2_0(l_collidableInterfaceCompositeInterface) <= jm_getYP_0(l_ownerLayer))))) || jt(jb(jm_getYP_0(l_collidableInterfaceCompositeInterface) >= jm_getY2_0(l_ownerLayer))))) || jt(jb(jm_getXP_0(l_collidableInterfaceCompositeInterface) >= jm_getX2_0(l_ownerLayer))))) {
                return 0
            } else {
                return 1
            }
        }
        return 0
    return 0
    return 0
}
func CollidableRTSBehavior__m_collide_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_collisionTypeFactory int64 = CollisionTypeFactory__s_getInstance_0()
        _ = l_collisionTypeFactory
        if (jexc != 0) {
    return 0
    }
        var l_collisionType int64 = jm_getCollisionTypeWith_1__hO__xCollidableCompositeLayer(jm_getCollidableInferface_0(l_collidableInterfaceCompositeInterface), l_ownerLayer)
        _ = l_collisionType
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_collisionType == jgetf_PICKUP(l_collisionTypeFactory))) {
        } else if jt(jb(l_collisionType == jgetf_COLLISION(l_collisionTypeFactory))) {
            CollidableDestroyableDamageableBehavior__m_collide_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collidableInterfaceCompositeInterface)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_collideNone_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collidableInterfaceCompositeInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CollidableRTSBehavior__m_collideNone_2__pOO(this int64, p_ownerLayer int64, p_collidableInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterface int64 = p_collidableInterface
    _ = l_collidableInterface
    return 0
    return 0
}

