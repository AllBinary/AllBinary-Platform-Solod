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

// jclass ArcedMultiBeamWeaponPart extends BasicWeaponPart
// jfield ArcedMultiBeamWeaponPart weaponLayerCircularStaticPool total TOTAL_ANGLE
var ArcedMultiBeamWeaponPart__sinit int64 = 0
func ArcedMultiBeamWeaponPart__clinit() int64 {
    if (ArcedMultiBeamWeaponPart__sinit != 0) {
        return 0
    }
    ArcedMultiBeamWeaponPart__sinit = 1
    BasicWeaponPart__clinit()
    return 0
    return 0
}
func ArcedMultiBeamWeaponPart__initFields(this int64) int64 {
    ArcedMultiBeamWeaponPart__uset_TOTAL_ANGLE(this, ji(jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ArcedMultiBeamWeaponPart__init_7(this int64, p_animationInterface int64, p_sourceLayerInterface int64, p_weaponLayerCircularStaticPool int64, p_total int64, p_weaponProperties int64, p_scoreableInterface int64, p_relativeRelationship int64) int64 {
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
        ArcedMultiBeamWeaponPart__initFields(this)
        ArcedMultiBeamWeaponPart__uset_total(this, l_total)
        ArcedMultiBeamWeaponPart__uset_weaponLayerCircularStaticPool(this, l_weaponLayerCircularStaticPool)
    return 0
    return 0
}
func ArcedMultiBeamWeaponPart__new_7(p_animationInterface int64, p_sourceLayerInterface int64, p_weaponLayerCircularStaticPool int64, p_total int64, p_weaponProperties int64, p_scoreableInterface int64, p_relativeRelationship int64) int64 {
    ArcedMultiBeamWeaponPart__clinit()
    var this int64 = jnew(jcid_ArcedMultiBeamWeaponPart, jsize_ArcedMultiBeamWeaponPart)
    _ = this
    ArcedMultiBeamWeaponPart__init_7(this, p_animationInterface, p_sourceLayerInterface, p_weaponLayerCircularStaticPool, p_total, p_weaponProperties, p_scoreableInterface, p_relativeRelationship)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ArcedMultiBeamWeaponPart__m_processScore_5__pOIIOO(this int64, p_allbinaryLayerManager int64, p_angle int64, p_otherAngle int64, p_weaponProperties int64, p_scoreableInterface int64) int64 {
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
        var l_increment int64 = jr_i16((jidiv((ji(ArcedMultiBeamWeaponPart__uget_total(this) - 1)), ArcedMultiBeamWeaponPart__uget_TOTAL_ANGLE(this))))
        _ = l_increment
        var l_minAngle int64 = jr_i16((ji(l_angle - (jishr((ji(l_increment * ArcedMultiBeamWeaponPart__uget_total(this))), 1)))))
        _ = l_minAngle
        var l_next int64 = 0
        _ = l_next
        var l_weaponLayer int64 = 0
        _ = l_weaponLayer
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75261 bool = true
_ = jfirst_N75261
            for {
                if (!jfirst_N75261) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75261 = false
                if (!jt(jb(l_index < ArcedMultiBeamWeaponPart__uget_total(this)))) {
                    break
                }
            l_weaponLayer = jm_getInstanceWeaponLayer_8__hUIIIIIOO(ArcedMultiBeamWeaponPart__uget_weaponLayerCircularStaticPool(this), jm_getOwnerLayerInterface_0(this), jm_getX_0(ArcedMultiBeamWeaponPart__uget_relativeRelationship(this)), jm_getY_0(ArcedMultiBeamWeaponPart__uget_relativeRelationship(this)), 0, (ji(l_minAngle + l_increment)), l_otherAngle, l_weaponProperties, l_scoreableInterface)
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

