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

// jclass CollidableDestroyableDamageableBehavior extends CollidableBaseBehavior
// jfield CollidableDestroyableDamageableBehavior damageUtil
var CollidableDestroyableDamageableBehavior__sinit int64 = 0
func CollidableDestroyableDamageableBehavior__clinit() int64 {
    if (CollidableDestroyableDamageableBehavior__sinit != 0) {
        return 0
    }
    CollidableDestroyableDamageableBehavior__sinit = 1
    CollidableBaseBehavior__clinit()
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__initFields(this int64) int64 {
    CollidableDestroyableDamageableBehavior__uset_damageUtil(this, DamageUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__init_1(this int64, p_collidable int64) int64 {
    var l_collidable int64 = p_collidable
    _ = l_collidable
        CollidableBaseBehavior__init_1(this, l_collidable)
        if (jexc != 0) {
    return 0
    }
        CollidableDestroyableDamageableBehavior__initFields(this)
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__new_1(p_collidable int64) int64 {
    CollidableDestroyableDamageableBehavior__clinit()
    var this int64 = jnew(jcid_CollidableDestroyableDamageableBehavior, jsize_CollidableDestroyableDamageableBehavior)
    _ = this
    CollidableDestroyableDamageableBehavior__init_1(this, p_collidable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableDestroyableDamageableBehavior__m_isCollision_2__pOO(this int64, p_ownerLayer int64, p_collisionLayer int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collisionLayer int64 = p_collisionLayer
    _ = l_collisionLayer
        if jt(jb(jr_aget(jm_getGroupInterface_0(l_ownerLayer), 0) != jr_aget(jm_getGroupInterface_0(l_collisionLayer), 0))) {
            return CollidableBaseBehavior__m_isCollision_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collisionLayer)
        }
        return 0
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__m_collide_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_ownerCollidableDestroyableDamageableLayer int64 = l_ownerLayer
        _ = l_ownerCollidableDestroyableDamageableLayer
        var l_collidableDestroyableDamageableLayer int64 = l_collidableInterfaceCompositeInterface
        _ = l_collidableDestroyableDamageableLayer
        jm_damage_2__hII(l_ownerCollidableDestroyableDamageableLayer, jm_getDamage_1__hI(l_collidableDestroyableDamageableLayer, 0), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__m_isCollisionInterface_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        ForcedLogUtil__s_log_2__hSO(jr_literal(&jls_da3e9b511655, "No Longer Used"), this)
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func CollidableDestroyableDamageableBehavior__m_collideInterface_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        ForcedLogUtil__s_log_2__hSO(jr_literal(&jls_da3e9b511655, "No Longer Used"), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_da3e9b511655 int64 = 0

