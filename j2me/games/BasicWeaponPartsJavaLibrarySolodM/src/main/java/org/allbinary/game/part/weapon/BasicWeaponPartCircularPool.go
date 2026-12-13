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
// jpackage org.allbinary.game.part.weapon

// jclass BasicWeaponPartCircularPool extends Object
// jfield BasicWeaponPartCircularPool basicWeaponPart
var BasicWeaponPartCircularPool__sinit int64 = 0
var BasicWeaponPartCircularPool__sv_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL int64 = 0
func BasicWeaponPartCircularPool__sget_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL() int64 {
    BasicWeaponPartCircularPool__clinit()
    return BasicWeaponPartCircularPool__sv_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL
    return 0
}
func BasicWeaponPartCircularPool__sset_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL(v int64) int64 {
    BasicWeaponPartCircularPool__clinit()
    BasicWeaponPartCircularPool__sv_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL = v
    return v
    return 0
}
func BasicWeaponPartCircularPool__clinit() int64 {
    if (BasicWeaponPartCircularPool__sinit != 0) {
        return 0
    }
    BasicWeaponPartCircularPool__sinit = 1
    Object__clinit()
    BasicWeaponPartCircularPool__sv_NULL_BASIC_WEAPON_PART_CIRCULAR_POOL = BasicWeaponPartCircularPool__new_0()
    return 0
    return 0
}
func BasicWeaponPartCircularPool__initFields(this int64) int64 {
    BasicWeaponPartCircularPool__uset_basicWeaponPart(this, BasicWeaponPart__sget_NULL_BASIC_WEAPON_PART())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicWeaponPartCircularPool__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicWeaponPartCircularPool__initFields(this)
    return 0
}
func BasicWeaponPartCircularPool__new_0() int64 {
    BasicWeaponPartCircularPool__clinit()
    var this int64 = jnew(jcid_BasicWeaponPartCircularPool, jsize_BasicWeaponPartCircularPool)
    _ = this
    BasicWeaponPartCircularPool__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicWeaponPartCircularPool__m_init_1__pO(this int64, p_basicWeaponPartFactoryInterface int64) int64 {
    var l_basicWeaponPartFactoryInterface int64 = p_basicWeaponPartFactoryInterface
    _ = l_basicWeaponPartFactoryInterface
        BasicWeaponPartCircularPool__uset_basicWeaponPart(this, jm_getInstance_0(l_basicWeaponPartFactoryInterface))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicWeaponPartCircularPool__m_getInstance_4__pOOOO(this int64, p_sourceLayerInterface int64, p_weaponProperties int64, p_scoreableInterface int64, p_relativeRelationship int64) int64 {
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
    var l_weaponProperties int64 = p_weaponProperties
    _ = l_weaponProperties
    var l_scoreableInterface int64 = p_scoreableInterface
    _ = l_scoreableInterface
    var l_relativeRelationship int64 = p_relativeRelationship
    _ = l_relativeRelationship
        jm_init_4__hOOOO__xAllBinaryLayer_WeaponProperties_ScoreableInterface_RelativeRelationship(BasicWeaponPartCircularPool__uget_basicWeaponPart(this), l_sourceLayerInterface, l_weaponProperties, l_scoreableInterface, l_relativeRelationship)
        if (jexc != 0) {
    return 0
    }
        return BasicWeaponPartCircularPool__uget_basicWeaponPart(this)
    return 0
    return 0
}

