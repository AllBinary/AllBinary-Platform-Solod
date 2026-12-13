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

// jclass WeaponProperties extends SimpleWeaponProperties
// jfield WeaponProperties reloadTime targetingTime speed MAX ZERO
var WeaponProperties__sinit int64 = 0
var WeaponProperties__sv_NULL_WEAPON_PROPERTIES int64 = 0
func WeaponProperties__sget_NULL_WEAPON_PROPERTIES() int64 {
    WeaponProperties__clinit()
    return WeaponProperties__sv_NULL_WEAPON_PROPERTIES
    return 0
}
func WeaponProperties__sset_NULL_WEAPON_PROPERTIES(v int64) int64 {
    WeaponProperties__clinit()
    WeaponProperties__sv_NULL_WEAPON_PROPERTIES = v
    return v
    return 0
}
var WeaponProperties__sv_messageSent int64 = 0
func WeaponProperties__sget_messageSent() int64 {
    WeaponProperties__clinit()
    return WeaponProperties__sv_messageSent
    return 0
}
func WeaponProperties__sset_messageSent(v int64) int64 {
    WeaponProperties__clinit()
    WeaponProperties__sv_messageSent = v
    return v
    return 0
}
var WeaponProperties__sv_DAMAGE int64 = 0
func WeaponProperties__sget_DAMAGE() int64 {
    WeaponProperties__clinit()
    return WeaponProperties__sv_DAMAGE
    return 0
}
func WeaponProperties__sset_DAMAGE(v int64) int64 {
    WeaponProperties__clinit()
    WeaponProperties__sv_DAMAGE = v
    return v
    return 0
}
var WeaponProperties__sv_RANGE int64 = 0
func WeaponProperties__sget_RANGE() int64 {
    WeaponProperties__clinit()
    return WeaponProperties__sv_RANGE
    return 0
}
func WeaponProperties__sset_RANGE(v int64) int64 {
    WeaponProperties__clinit()
    WeaponProperties__sv_RANGE = v
    return v
    return 0
}
var WeaponProperties__sv_RELOAD int64 = 0
func WeaponProperties__sget_RELOAD() int64 {
    WeaponProperties__clinit()
    return WeaponProperties__sv_RELOAD
    return 0
}
func WeaponProperties__sset_RELOAD(v int64) int64 {
    WeaponProperties__clinit()
    WeaponProperties__sv_RELOAD = v
    return v
    return 0
}
func WeaponProperties__clinit() int64 {
    if (WeaponProperties__sinit != 0) {
        return 0
    }
    WeaponProperties__sinit = 1
    SimpleWeaponProperties__clinit()
    WeaponProperties__sv_NULL_WEAPON_PROPERTIES = WeaponProperties__new_5(0, 0, 0, 0, jr_i16(0))
    WeaponProperties__sv_messageSent = 0
    WeaponProperties__sv_DAMAGE = jr_literal(&jls_d8e71efa8b34, "Damage: ")
    WeaponProperties__sv_RANGE = jr_literal(&jls_6df24afba4aa, "Range: ")
    WeaponProperties__sv_RELOAD = jr_literal(&jls_d7d3964a6d28, "Reload: ")
    return 0
    return 0
}
func WeaponProperties__initFields(this int64) int64 {
    WeaponProperties__uset_speed(this, BasicDecimal__sget_ZERO_BIGDECIMAL())
    if (jexc != 0) {
        return 0
    }
    WeaponProperties__uset_MAX(this, 10240)
    if (jexc != 0) {
        return 0
    }
    WeaponProperties__uset_ZERO(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WeaponProperties__init_5(this int64, p_reloadTime int64, p_targetingTime int64, p_speed int64, p_damage int64, p_dissipation int64) int64 {
    var l_reloadTime int64 = p_reloadTime
    _ = l_reloadTime
    var l_targetingTime int64 = p_targetingTime
    _ = l_targetingTime
    var l_speed int64 = p_speed
    _ = l_speed
    var l_damage int64 = p_damage
    _ = l_damage
    var l_dissipation int64 = p_dissipation
    _ = l_dissipation
    SimpleWeaponProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    WeaponProperties__initFields(this)
        if jt(jb(jt(jb(jt(jb(l_speed < WeaponProperties__uget_MAX(this))) && jt(jb(l_speed != 0)))) && jt(jnot(WeaponProperties__sget_messageSent())))) {
            var l_MESSAGE int64 = jr_literal(&jls_f29ca0b25f85, "Danger Danger Danger: Speed probably to slow if using 1 degree calculations as velocity for a single axis could be below 1024: ")
            _ = l_MESSAGE
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(StringMaker__new_0(), l_MESSAGE), l_speed)), this, jgetf_CONSTRUCTOR(l_commonStrings))
            if (jexc != 0) {
    return 0
    }
            WeaponProperties__sset_messageSent(1)
        }
        jm_setReloadTime_1__hL(this, l_reloadTime)
        if (jexc != 0) {
    return 0
    }
        jm_setTargetingTime_1__hL(this, l_targetingTime)
        if (jexc != 0) {
    return 0
    }
        jm_setDamage_1__hI(this, l_damage)
        if (jexc != 0) {
    return 0
    }
        jm_setDissipation_1__hI(this, l_dissipation)
        if (jexc != 0) {
    return 0
    }
        jm_setSpeed_1__hO__xBasicDecimal(this, BasicDecimal__new_1(l_speed))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_dissipation != WeaponProperties__uget_ZERO(this))) {
            var l_unscaledDamage int64 = jlmul(jm_getUnscaled_0(WeaponProperties__uget_speed(this)), l_damage)
            _ = l_unscaledDamage
            if (jexc != 0) {
    return 0
    }
            var l_scaledDissipation int64 = ji(l_dissipation * jm_getScaledFactorValue_0(WeaponProperties__uget_speed(this)))
            _ = l_scaledDissipation
            if (jexc != 0) {
    return 0
    }
            var l_value int64 = (jldiv(l_unscaledDamage, l_scaledDissipation))
            _ = l_value
            jm_setRange_1__hI(this, jidiv(ji((jlmul(l_value, 9))), 10))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func WeaponProperties__new_5(p_reloadTime int64, p_targetingTime int64, p_speed int64, p_damage int64, p_dissipation int64) int64 {
    WeaponProperties__clinit()
    var this int64 = jnew(jcid_WeaponProperties, jsize_WeaponProperties)
    _ = this
    WeaponProperties__init_5(this, p_reloadTime, p_targetingTime, p_speed, p_damage, p_dissipation)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WeaponProperties__m_setReloadTime_1__pL(this int64, p_reloadTime int64) int64 {
    var l_reloadTime int64 = p_reloadTime
    _ = l_reloadTime
        WeaponProperties__uset_reloadTime(this, l_reloadTime)
    return 0
    return 0
}
func WeaponProperties__m_getReloadTime_0(this int64) int64 {
        return WeaponProperties__uget_reloadTime(this)
    return 0
    return 0
}
func WeaponProperties__m_setTargetingTime_1__pL(this int64, p_targetingTime int64) int64 {
    var l_targetingTime int64 = p_targetingTime
    _ = l_targetingTime
        WeaponProperties__uset_targetingTime(this, l_targetingTime)
    return 0
    return 0
}
func WeaponProperties__m_getTargetingTime_0(this int64) int64 {
        return WeaponProperties__uget_targetingTime(this)
    return 0
    return 0
}
func WeaponProperties__m_getSpeed_0(this int64) int64 {
        return WeaponProperties__uget_speed(this)
    return 0
    return 0
}
func WeaponProperties__m_setSpeed_1__pO(this int64, p_speed int64) int64 {
    var l_speed int64 = p_speed
    _ = l_speed
        WeaponProperties__uset_speed(this, l_speed)
    return 0
    return 0
}
func WeaponProperties__m_getDamageI_1__pI(this int64, p_range int64) int64 {
    var l_range int64 = p_range
    _ = l_range
        return ji(jm_getDamage_0(this) - (jidiv((ji(jm_getDissipation_0(this) * l_range)), jm_getScaled_0(WeaponProperties__uget_speed(this)))))
    return 0
    return 0
}
func WeaponProperties__m_toStringArray_0(this int64) int64 {
        var l_index int64 = 0
        _ = l_index
        var l_stringArray int64 = jr_newArray(3)
        _ = l_stringArray
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_stringArray, jr_postinc(&l_index), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_DAMAGE()), jm_getDamage_0(this))))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_stringArray, jr_postinc(&l_index), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_RANGE()), jm_getRange_0(this))))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_stringArray, jr_postinc(&l_index), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_RELOAD()), jm_getReloadTime_0(this))))
        if (jexc != 0) {
    return 0
    }
        return l_stringArray
    return 0
    return 0
}
func WeaponProperties__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_DAMAGE()), jm_getDamage_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_RANGE()), jm_getRange_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(jm_append_1__hS(l_stringBuffer, WeaponProperties__sget_RELOAD()), jm_getReloadTime_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_d8e71efa8b34 int64 = 0
var jls_6df24afba4aa int64 = 0
var jls_d7d3964a6d28 int64 = 0
var jls_f29ca0b25f85 int64 = 0

