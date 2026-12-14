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
// jpackage org.allbinary.game.combat.damage

// jclass DamageableBaseBehavior extends Object implements DamageableInterface
var DamageableBaseBehavior__sinit int64 = 0
var DamageableBaseBehavior__sv_instance int64 = 0
func DamageableBaseBehavior__sget_instance() int64 {
    DamageableBaseBehavior__clinit()
    return DamageableBaseBehavior__sv_instance
    return 0
}
func DamageableBaseBehavior__sset_instance(v int64) int64 {
    DamageableBaseBehavior__clinit()
    DamageableBaseBehavior__sv_instance = v
    return v
    return 0
}
func DamageableBaseBehavior__clinit() int64 {
    if (DamageableBaseBehavior__sinit != 0) {
        return 0
    }
    DamageableBaseBehavior__sinit = 1
    Object__clinit()
    DamageableBaseBehavior__sv_instance = DamageableBaseBehavior__new_0()
    return 0
    return 0
}
func DamageableBaseBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func DamageableBaseBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DamageableBaseBehavior__initFields(this)
    return 0
}
func DamageableBaseBehavior__new_0() int64 {
    DamageableBaseBehavior__clinit()
    var this int64 = jnew(jcid_DamageableBaseBehavior, jsize_DamageableBaseBehavior)
    _ = this
    DamageableBaseBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DamageableBaseBehavior__s_getInstance_0() int64 {
    DamageableBaseBehavior__clinit()
        return DamageableBaseBehavior__sget_instance()
    return 0
    return 0
}
func DamageableBaseBehavior__m_getName_0(this int64) int64 {
        return jm_getName_0(jr_classObject(jclass(this)))
    return 0
    return 0
}
func DamageableBaseBehavior__m_damage_2__pII(this int64, p_damage int64, p_damageType int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
    var l_damageType int64 = p_damageType
    _ = l_damageType
    return 0
    return 0
}
func DamageableBaseBehavior__m_getDamage_1__pI(this int64, p_damageType int64) int64 {
    var l_damageType int64 = p_damageType
    _ = l_damageType
        return 6000
    return 0
    return 0
}

