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
// jpackage org.allbinary.game.ag.layer.weapon.mine

// jclass MineLayer extends SimpleWeaponLayer
// jfield MineLayer viewPositionEventHandler
var MineLayer__sinit int64 = 0
var MineLayer__sv_NAME int64 = 0
func MineLayer__sget_NAME() int64 {
    MineLayer__clinit()
    return MineLayer__sv_NAME
    return 0
}
func MineLayer__sset_NAME(v int64) int64 {
    MineLayer__clinit()
    MineLayer__sv_NAME = v
    return v
    return 0
}
func MineLayer__clinit() int64 {
    if (MineLayer__sinit != 0) {
        return 0
    }
    MineLayer__sinit = 1
    SimpleWeaponLayer__clinit()
    MineLayer__sv_NAME = jr_literal(&jls_2edfd3618d88, "MineLayer")
    return 0
    return 0
}
func MineLayer__initFields(this int64) int64 {
    MineLayer__uset_viewPositionEventHandler(this, ViewPositionEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MineLayer__init_1(this int64, p_viewPosition int64) int64 {
    var l_viewPosition int64 = p_viewPosition
    _ = l_viewPosition
        SimpleWeaponLayer__init_8(this, MineLayer__sget_NAME(), RemoteInfo__sget_REMOTE_INFO(), (-1), jm_getMovmentInstance_0(NoMovementFactory__s_getInstance_0()), jm_getInstance_1__hI(jm_get_1__hS(FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0(), jgetf_RESOURCE(MineWeaponResources__s_getInstance_0())), 0), SimpleWeaponLayer__s_createDestroyed_0(), Rectangle__new_3(jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()), 10, 10), l_viewPosition)
        if (jexc != 0) {
    return 0
    }
        MineLayer__initFields(this)
    return 0
    return 0
}
func MineLayer__new_1(p_viewPosition int64) int64 {
    MineLayer__clinit()
    var this int64 = jnew(jcid_MineLayer, jsize_MineLayer)
    _ = this
    MineLayer__init_1(this, p_viewPosition)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MineLayer__m_initXYZ_3__pIII(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        jm_setPosition_3__hIII(this, ji(l_x + 5), ji(l_y + 5), l_z)
        if (jexc != 0) {
    return 0
    }
        jm_addListener_1__hO__xAllBinaryLayer(MineLayer__uget_viewPositionEventHandler(this), this)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hU(SecondaryPlayerQueueFactory__s_getInstance_0(), DropWeaponSound__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MineLayer__m_damage_2__pII(this int64, p_damage int64, p_damageType int64) int64 {
    var l_damage int64 = p_damage
    _ = l_damage
    var l_damageType int64 = p_damageType
    _ = l_damageType
        MineLayer__uset_totalDamage(this, ji(jm_getInitDamage_0(this) + 1))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MineLayer__m_getDamage_1__pI(this int64, p_damageType int64) int64 {
    var l_damageType int64 = p_damageType
    _ = l_damageType
        SimpleWeaponLayer__m_getDamage_1__hI(this, l_damageType)
        if (jexc != 0) {
    return 0
    }
        return jm_getInitDamage_0(this)
    return 0
    return 0
}
func MineLayer__m_setDestroyed_1__pZ(this int64, p_destroyed int64) int64 {
    var l_destroyed int64 = p_destroyed
    _ = l_destroyed
        SimpleWeaponLayer__m_setDestroyed_1__hZ(this, l_destroyed)
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDestroyed_0(this)) {
            jm_removeListener_1__hO(MineLayer__uget_viewPositionEventHandler(this), this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_2edfd3618d88 int64 = 0

