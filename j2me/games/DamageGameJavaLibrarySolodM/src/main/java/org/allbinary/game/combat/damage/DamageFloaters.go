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

// jclass DamageFloaters extends Paintable
var DamageFloaters__sinit int64 = 0
var DamageFloaters__sv_SINGLETON int64 = 0
func DamageFloaters__sget_SINGLETON() int64 {
    DamageFloaters__clinit()
    return DamageFloaters__sv_SINGLETON
    return 0
}
func DamageFloaters__sset_SINGLETON(v int64) int64 {
    DamageFloaters__clinit()
    DamageFloaters__sv_SINGLETON = v
    return v
    return 0
}
func DamageFloaters__clinit() int64 {
    if (DamageFloaters__sinit != 0) {
        return 0
    }
    DamageFloaters__sinit = 1
    Paintable__clinit()
    DamageFloaters__sv_SINGLETON = DamageFloaters__new_0()
    return 0
    return 0
}
func DamageFloaters__initFields(this int64) int64 {
    return 0
    return 0
}
func DamageFloaters__init_0(this int64) int64 {
    Paintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DamageFloaters__initFields(this)
    return 0
}
func DamageFloaters__new_0() int64 {
    DamageFloaters__clinit()
    var this int64 = jnew(jcid_DamageFloaters, jsize_DamageFloaters)
    _ = this
    DamageFloaters__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DamageFloaters__s_getInstance_0() int64 {
    DamageFloaters__clinit()
        return DamageFloaters__sget_SINGLETON()
    return 0
    return 0
}
func DamageFloaters__m_add_1__pI(this int64, p_damage int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
    return 0
    return 0
}

