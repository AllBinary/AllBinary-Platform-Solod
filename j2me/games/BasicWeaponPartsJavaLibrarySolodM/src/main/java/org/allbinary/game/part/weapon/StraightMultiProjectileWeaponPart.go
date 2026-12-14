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

// jclass StraightMultiProjectileWeaponPart extends BasicWeaponPart
// jfield StraightMultiProjectileWeaponPart weaponLayerCircularStaticPool total noDecimalTrigTable
var StraightMultiProjectileWeaponPart__sinit int64 = 0
func StraightMultiProjectileWeaponPart__clinit() int64 {
    if (StraightMultiProjectileWeaponPart__sinit != 0) {
        return 0
    }
    StraightMultiProjectileWeaponPart__sinit = 1
    BasicWeaponPart__clinit()
    return 0
    return 0
}
func StraightMultiProjectileWeaponPart__initFields(this int64) int64 {
    StraightMultiProjectileWeaponPart__uset_noDecimalTrigTable(this, NoDecimalTrigTable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func StraightMultiProjectileWeaponPart__s_createStraightMultiProjectileWeaponPart_2__pOO(p_animationInterface int64, p_weaponLayerCircularStaticPool int64) int64 {
    StraightMultiProjectileWeaponPart__clinit()
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    var l_weaponLayerCircularStaticPool int64 = p_weaponLayerCircularStaticPool
    _ = l_weaponLayerCircularStaticPool
        return StraightMultiProjectileWeaponPart__new_7(l_animationInterface, AllBinaryLayer__sget_NULL_ALLBINARY_LAYER(), l_weaponLayerCircularStaticPool, 2, WeaponProperties__sget_NULL_WEAPON_PROPERTIES(), NoScoreable__s_getInstance_0(), RelativeRelationship__sget_NULL_RELATIVE_RELATIONSHIP())
    return 0
    return 0
}
func StraightMultiProjectileWeaponPart__init_7(this int64, p_animationInterface int64, p_sourceLayerInterface int64, p_weaponLayerCircularStaticPool int64, p_total int64, p_weaponProperties int64, p_scoreableInterface int64, p_relativeRelationship int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    var l_sourceLayerInterface int64 = p_sourceLayerInterface
    _ = l_sourceLayerInterface
    var l_weaponLayerCircularStaticPool int64 = p_weaponLayerCircularStaticPool
    _ = l_weaponLayerCircularStaticPool
    var l_total int64 = p_total
    _ = l_total
    var l_weaponProperties int64 = p_weaponProperties
    _ = l_weaponProperties
    var l_scoreableInterface int64 = p_scoreableInterface
    _ = l_scoreableInterface
    var l_relativeRelationship int64 = p_relativeRelationship
    _ = l_relativeRelationship
        BasicWeaponPart__init_5(this, l_animationInterface, l_sourceLayerInterface, l_weaponProperties, l_scoreableInterface, l_relativeRelationship)
        if (jexc != 0) {
    return 0
    }
        StraightMultiProjectileWeaponPart__initFields(this)
        StraightMultiProjectileWeaponPart__uset_total(this, l_total)
        StraightMultiProjectileWeaponPart__uset_weaponLayerCircularStaticPool(this, l_weaponLayerCircularStaticPool)
    return 0
    return 0
}
func StraightMultiProjectileWeaponPart__new_7(p_animationInterface int64, p_sourceLayerInterface int64, p_weaponLayerCircularStaticPool int64, p_total int64, p_weaponProperties int64, p_scoreableInterface int64, p_relativeRelationship int64) int64 {
    StraightMultiProjectileWeaponPart__clinit()
    var this int64 = jnew(jcid_StraightMultiProjectileWeaponPart, jsize_StraightMultiProjectileWeaponPart)
    _ = this
    StraightMultiProjectileWeaponPart__init_7(this, p_animationInterface, p_sourceLayerInterface, p_weaponLayerCircularStaticPool, p_total, p_weaponProperties, p_scoreableInterface, p_relativeRelationship)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StraightMultiProjectileWeaponPart__m_processScore_5__pOIIOO(this int64, p_allbinaryLayerManager int64, p_angle int64, p_otherAngle int64, p_weaponProperties int64, p_scoreableInterface int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_angle int64 = p_angle
    _ = l_angle
    var l_otherAngle int64 = p_otherAngle
    _ = l_otherAngle
    var l_weaponProperties int64 = p_weaponProperties
    _ = l_weaponProperties
    var l_scoreableInterface int64 = p_scoreableInterface
    _ = l_scoreableInterface
        var l_sourceLayerInterface int64 = jm_getOwnerLayerInterface_0(this)
        _ = l_sourceLayerInterface
        if (jexc != 0) {
    return 0
    }
        var l_reducedWidth int64 = (jidiv(ji(jm_getWidth_0(l_sourceLayerInterface) * 8), 10))
        _ = l_reducedWidth
        if (jexc != 0) {
    return 0
    }
        var l_halfWidth int64 = (jishr(l_reducedWidth, 1))
        _ = l_halfWidth
        var l_x int64 = jm_getX_0(StraightMultiProjectileWeaponPart__uget_relativeRelationship(this))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getY_0(StraightMultiProjectileWeaponPart__uget_relativeRelationship(this))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_sine int64 = 0
        _ = l_sine
        var l_beamX int64 = 0
        _ = l_beamX
        var l_cosine int64 = 0
        _ = l_cosine
        var l_beamY int64 = 0
        _ = l_beamY
        var l_weaponLayer int64 = 0
        _ = l_weaponLayer
        var l_increment int64 = jidiv(l_reducedWidth, (ji(StraightMultiProjectileWeaponPart__uget_total(this) - 1)))
        _ = l_increment
        var l_next int64 = ji(0 - l_halfWidth)
        _ = l_next
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75768 bool = true
_ = jfirst_N75768
            for {
                if (!jfirst_N75768) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75768 = false
                if (!jt(jb(l_index < StraightMultiProjectileWeaponPart__uget_total(this)))) {
                    break
                }
            l_sine = (jlmul(l_next, jm_sin_1__hI(StraightMultiProjectileWeaponPart__uget_noDecimalTrigTable(this), l_angle)))
            if (jexc != 0) {
    break
    }
            l_beamX = ji((jldiv(l_sine, jgetf_SCALE(StraightMultiProjectileWeaponPart__uget_noDecimalTrigTable(this)))))
            l_cosine = (jlmul(l_next, jm_cos_1__hI(StraightMultiProjectileWeaponPart__uget_noDecimalTrigTable(this), l_angle)))
            if (jexc != 0) {
    break
    }
            l_beamY = ji(0 - ji((jldiv(l_cosine, jgetf_SCALE(StraightMultiProjectileWeaponPart__uget_noDecimalTrigTable(this))))))
            l_weaponLayer = jm_getInstanceWeaponLayer_8__hOIIIIIOO__xAllBinaryLayer_int_int_int_int_int_WeaponProperties_ScoreableInterface(StraightMultiProjectileWeaponPart__uget_weaponLayerCircularStaticPool(this), l_sourceLayerInterface, ji(l_x + l_beamX), ji(l_y + l_beamY), 0, l_angle, l_otherAngle, l_weaponProperties, l_scoreableInterface)
            if (jexc != 0) {
    break
    }
            jm_append_1__hO__xWeaponLayer(l_allbinaryLayerManager, l_weaponLayer)
            if (jexc != 0) {
    break
    }
            l_next = ji(l_next + l_increment)
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

