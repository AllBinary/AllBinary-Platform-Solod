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

// jclass DamageUtil extends Object
// jfield DamageUtil logUtil COLLIDE
var DamageUtil__sinit int64 = 0
var DamageUtil__sv_instance int64 = 0
func DamageUtil__sget_instance() int64 {
    DamageUtil__clinit()
    return DamageUtil__sv_instance
    return 0
}
func DamageUtil__sset_instance(v int64) int64 {
    DamageUtil__clinit()
    DamageUtil__sv_instance = v
    return v
    return 0
}
func DamageUtil__clinit() int64 {
    if (DamageUtil__sinit != 0) {
        return 0
    }
    DamageUtil__sinit = 1
    Object__clinit()
    DamageUtil__sv_instance = DamageUtil__new_0()
    return 0
    return 0
}
func DamageUtil__initFields(this int64) int64 {
    DamageUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    DamageUtil__uset_COLLIDE(this, jr_literal(&jls_890579499b63, "collide"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DamageUtil__s_getInstance_0() int64 {
    DamageUtil__clinit()
        return DamageUtil__sget_instance()
    return 0
    return 0
}
func DamageUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DamageUtil__initFields(this)
    return 0
    return 0
}
func DamageUtil__new_0() int64 {
    DamageUtil__clinit()
    var this int64 = jnew(jcid_DamageUtil, jsize_DamageUtil)
    _ = this
    DamageUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DamageUtil__m_process_2__pOO(this int64, p_damageableInterface int64, p_damageableInterface2 int64) int64 {
    var l_damageableInterface int64 = p_damageableInterface
    _ = l_damageableInterface
    var l_damageableInterface2 int64 = p_damageableInterface2
    _ = l_damageableInterface2
        jm_damage_2__hII(l_damageableInterface, jm_getDamage_1__hI(l_damageableInterface2, 0), 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DamageUtil__m_debugDamage_2__pOO(this int64, p_collidableInterfaceCompositeInterface1 int64, p_collidableInterfaceCompositeInterface int64) int64 {
    var l_collidableInterfaceCompositeInterface1 int64 = p_collidableInterfaceCompositeInterface1
    _ = l_collidableInterfaceCompositeInterface1
    var l_collidableInterfaceCompositeInterface int64 = p_collidableInterfaceCompositeInterface
    _ = l_collidableInterfaceCompositeInterface
        var l_collidableDestroyableDamageableLayer int64 = l_collidableInterfaceCompositeInterface
        _ = l_collidableDestroyableDamageableLayer
        var l_damage int64 = jm_getDamage_1__hI(l_collidableDestroyableDamageableLayer, 0)
        _ = l_damage
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_damage > 20000)) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_90e402ce66b1, "Collision "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_0(l_collidableInterfaceCompositeInterface1))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0bb3e1b15cdd, " with: "))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_0(l_collidableInterfaceCompositeInterface))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_90a945913b82, " damage: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_damage)
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS__xString_CollidableCompositeLayer_String(DamageUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), l_collidableInterfaceCompositeInterface1, DamageUtil__uget_COLLIDE(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_890579499b63 int64 = 0
var jls_90e402ce66b1 int64 = 0
var jls_0bb3e1b15cdd int64 = 0
var jls_90a945913b82 int64 = 0

