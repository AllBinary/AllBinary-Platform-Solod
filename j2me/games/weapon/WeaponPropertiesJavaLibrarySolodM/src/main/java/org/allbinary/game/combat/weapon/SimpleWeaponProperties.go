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
// jpackage org.allbinary.game.combat.weapon

// jclass SimpleWeaponProperties extends Object
// jfield SimpleWeaponProperties damage dissipation range
var SimpleWeaponProperties__sinit int64 = 0
func SimpleWeaponProperties__clinit() int64 {
    if (SimpleWeaponProperties__sinit != 0) {
        return 0
    }
    SimpleWeaponProperties__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func SimpleWeaponProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleWeaponProperties__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimpleWeaponProperties__initFields(this)
    return 0
}
func SimpleWeaponProperties__new_0() int64 {
    SimpleWeaponProperties__clinit()
    var this int64 = jnew(jcid_SimpleWeaponProperties, jsize_SimpleWeaponProperties)
    _ = this
    SimpleWeaponProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimpleWeaponProperties__m_set_1__pO(this int64, p_simpleWeaponProperties int64) int64 {
    var l_simpleWeaponProperties int64 = p_simpleWeaponProperties
    _ = l_simpleWeaponProperties
        jm_setDamage_1__hI(this, jm_getDamage_0(l_simpleWeaponProperties))
        if (jexc != 0) {
    return 0
    }
        jm_setDissipation_1__hI(this, jm_getDissipation_0(l_simpleWeaponProperties))
        if (jexc != 0) {
    return 0
    }
        jm_setRange_1__hI(this, jm_getRange_0(l_simpleWeaponProperties))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SimpleWeaponProperties__m_setDamage_1__pI(this int64, p_damage int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
        SimpleWeaponProperties__uset_damage(this, l_damage)
    return 0
    return 0
}
func SimpleWeaponProperties__m_getDamage_0(this int64) int64 {
        return SimpleWeaponProperties__uget_damage(this)
    return 0
    return 0
}
func SimpleWeaponProperties__m_setDissipation_1__pI(this int64, p_dissipation int64) int64 {
    var l_dissipation int64 = p_dissipation
    _ = l_dissipation
        SimpleWeaponProperties__uset_dissipation(this, l_dissipation)
    return 0
    return 0
}
func SimpleWeaponProperties__m_getDissipation_0(this int64) int64 {
        return SimpleWeaponProperties__uget_dissipation(this)
    return 0
    return 0
}
func SimpleWeaponProperties__m_getRange_0(this int64) int64 {
        return SimpleWeaponProperties__uget_range(this)
    return 0
    return 0
}
func SimpleWeaponProperties__m_setRange_1__pI(this int64, p_range int64) int64 {
    var l_range int64 = p_range
    _ = l_range
        SimpleWeaponProperties__uset_range(this, l_range)
    return 0
    return 0
}

