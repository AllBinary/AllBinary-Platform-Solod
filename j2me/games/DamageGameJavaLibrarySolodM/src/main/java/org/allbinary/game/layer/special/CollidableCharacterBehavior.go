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
// jpackage org.allbinary.game.layer.special

// jclass CollidableCharacterBehavior extends CollidableDestroyableDamageableBehavior
var CollidableCharacterBehavior__sinit int64 = 0
func CollidableCharacterBehavior__clinit() int64 {
    if (CollidableCharacterBehavior__sinit != 0) {
        return 0
    }
    CollidableCharacterBehavior__sinit = 1
    CollidableDestroyableDamageableBehavior__clinit()
    return 0
    return 0
}
func CollidableCharacterBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func CollidableCharacterBehavior__init_1(this int64, p_collidable int64) int64 {
    var l_collidable int64 = p_collidable
    _ = l_collidable
        CollidableDestroyableDamageableBehavior__init_1(this, l_collidable)
        if (jexc != 0) {
    return 0
    }
        CollidableCharacterBehavior__initFields(this)
    return 0
    return 0
}
func CollidableCharacterBehavior__new_1(p_collidable int64) int64 {
    CollidableCharacterBehavior__clinit()
    var this int64 = jnew(jcid_CollidableCharacterBehavior, jsize_CollidableCharacterBehavior)
    _ = this
    CollidableCharacterBehavior__init_1(this, p_collidable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableCharacterBehavior__m_collide_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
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
            var l_collidableDestroyableDamageableLayer int64 = l_ownerLayer
            _ = l_collidableDestroyableDamageableLayer
            jm_doPickupLayer_1__hO__xPickedUpLayerInterface(jm_getPickupBehavior_0(l_collidableDestroyableDamageableLayer), l_collidableInterfaceCompositeInterface)
            if (jexc != 0) {
    return 0
    }
        } else {
            CollidableDestroyableDamageableBehavior__m_collide_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collidableInterfaceCompositeInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CollidableCharacterBehavior__m_collideInterface_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        ForcedLogUtil__s_log_2__hSO(jgetf_NOT_IMPLEMENTED(CollidableCharacterBehavior__uget_commonStrings(this)), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

