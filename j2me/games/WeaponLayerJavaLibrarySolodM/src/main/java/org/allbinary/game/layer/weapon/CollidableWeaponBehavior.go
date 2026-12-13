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
// jpackage org.allbinary.game.layer.weapon

// jclass CollidableWeaponBehavior extends CollidableDestroyableDamageableBehavior
// jfield CollidableWeaponBehavior collided collisionHelper
var CollidableWeaponBehavior__sinit int64 = 0
var CollidableWeaponBehavior__sv_NULL_COLLIDABLE_WEAPON_BEHAVIOR int64 = 0
func CollidableWeaponBehavior__sget_NULL_COLLIDABLE_WEAPON_BEHAVIOR() int64 {
    CollidableWeaponBehavior__clinit()
    return CollidableWeaponBehavior__sv_NULL_COLLIDABLE_WEAPON_BEHAVIOR
    return 0
}
func CollidableWeaponBehavior__sset_NULL_COLLIDABLE_WEAPON_BEHAVIOR(v int64) int64 {
    CollidableWeaponBehavior__clinit()
    CollidableWeaponBehavior__sv_NULL_COLLIDABLE_WEAPON_BEHAVIOR = v
    return v
    return 0
}
func CollidableWeaponBehavior__clinit() int64 {
    if (CollidableWeaponBehavior__sinit != 0) {
        return 0
    }
    CollidableWeaponBehavior__sinit = 1
    CollidableDestroyableDamageableBehavior__clinit()
    CollidableWeaponBehavior__sv_NULL_COLLIDABLE_WEAPON_BEHAVIOR = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func CollidableWeaponBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func CollidableWeaponBehavior__s_getNullInstance_0() int64 {
    CollidableWeaponBehavior__clinit()
        if jt(jb(CollidableWeaponBehavior__sget_NULL_COLLIDABLE_WEAPON_BEHAVIOR() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            CollidableWeaponBehavior__sset_NULL_COLLIDABLE_WEAPON_BEHAVIOR(CollidableWeaponBehavior__new_1(0))
            if (jexc != 0) {
    return 0
    }
        }
        return CollidableWeaponBehavior__sget_NULL_COLLIDABLE_WEAPON_BEHAVIOR()
    return 0
    return 0
}
func CollidableWeaponBehavior__init_1(this int64, p_collidable int64) int64 {
    var l_collidable int64 = p_collidable
    _ = l_collidable
        CollidableDestroyableDamageableBehavior__init_1(this, l_collidable)
        if (jexc != 0) {
    return 0
    }
        CollidableWeaponBehavior__initFields(this)
        jm_setCollided_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_setCollidable_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
        CollidableWeaponBehavior__uset_collisionHelper(this, CollidableHelperFactory__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CollidableWeaponBehavior__new_1(p_collidable int64) int64 {
    CollidableWeaponBehavior__clinit()
    var this int64 = jnew(jcid_CollidableWeaponBehavior, jsize_CollidableWeaponBehavior)
    _ = this
    CollidableWeaponBehavior__init_1(this, p_collidable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableWeaponBehavior__m_init_1__pO(this int64, p_sourceLayerInterface int64) int64 {
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
        jm_setCollided_1__hZ(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_setOwnerLayerInterface_1__hO__xAllBinaryLayer(CollidableWeaponBehavior__uget_collisionHelper(this), l_sourceLayerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CollidableWeaponBehavior__m_isCollision_2__pOO(this int64, p_ownerLayer int64, p_collisionLayer int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collisionLayer int64 = p_collisionLayer
    _ = l_collisionLayer
        if jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(CollidableWeaponBehavior__uget_collisionHelper(this), l_collisionLayer)) {
            if jt(jb(jr_aget(jm_getGroupInterface_0(l_ownerLayer), 0) != jr_aget(jm_getGroupInterface_0(l_collisionLayer), 0))) {
                return CollidableDestroyableDamageableBehavior__m_isCollision_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collisionLayer)
            }
        }
        return 0
    return 0
    return 0
}
func CollidableWeaponBehavior__m_collide_2__pOO(this int64, p_ownerLayer int64, p_collisionLayer int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collisionLayer int64 = p_collisionLayer
    _ = l_collisionLayer
        CollidableDestroyableDamageableBehavior__m_collide_2__hOO__xCollidableCompositeLayer_CollidableCompositeLayer(this, l_ownerLayer, l_collisionLayer)
        if (jexc != 0) {
    return 0
    }
        CollidableWeaponBehavior__uset_collided(this, 1)
    return 0
    return 0
}
func CollidableWeaponBehavior__m_isCollisionInterface_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        if jt(jm_isCollidable_1__hO__xCollidableCompositeLayer(CollidableWeaponBehavior__uget_collisionHelper(this), l_collidableInterfaceCompositeInterface)) {
            var l_layerInterface int64 = l_collidableInterfaceCompositeInterface
            _ = l_layerInterface
            if jt(jb(jr_aget(jm_getGroupInterface_0(l_ownerLayer), 0) != jr_aget(jm_getGroupInterface_0(l_layerInterface), 0))) {
                if jt(jm_isCollision_2__hOO__xCollidableCompositeLayer_AllBinaryLayer(CollidableWeaponBehavior__uget_layerCollisionUtil(this), l_ownerLayer, l_layerInterface)) {
                    return 1
                }
            }
        }
        return 0
    return 0
    return 0
}
func CollidableWeaponBehavior__m_collideInterface_2__pOO(this int64, p_ownerLayer int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_ownerLayer int64 = p_ownerLayer
    _ = l_ownerLayer
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_ownerDamageableInterface int64 = l_ownerLayer
        _ = l_ownerDamageableInterface
        var l_damageableInterface int64 = l_collidableInterfaceCompositeInterface
        _ = l_damageableInterface
        jm_process_2__hOO__xDamageableInterface_DamageableInterface(CollidableWeaponBehavior__uget_damageUtil(this), l_ownerDamageableInterface, l_damageableInterface)
        if (jexc != 0) {
    return 0
    }
        CollidableWeaponBehavior__uset_collided(this, 1)
    return 0
    return 0
}
func CollidableWeaponBehavior__m_getCollisionTypeWith_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        return jgetf_COLLISION(CollisionTypeFactory__s_getInstance_0())
    return 0
    return 0
}
func CollidableWeaponBehavior__m_isCollided_0(this int64) int64 {
        return CollidableWeaponBehavior__uget_collided(this)
    return 0
    return 0
}
func CollidableWeaponBehavior__m_setCollided_1__pZ(this int64, p_collided int64) int64 {
    var l_collided int64 = p_collided
    _ = l_collided
        CollidableWeaponBehavior__uset_collided(this, l_collided)
    return 0
    return 0
}

