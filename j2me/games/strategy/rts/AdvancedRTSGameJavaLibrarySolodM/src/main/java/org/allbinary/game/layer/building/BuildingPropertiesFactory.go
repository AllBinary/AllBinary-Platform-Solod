// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.game.layer.building

// jclass BuildingPropertiesFactory extends Object
// jfield BuildingPropertiesFactory damageFloatersPaintableInterface
var BuildingPropertiesFactory__sinit int64 = 0
var BuildingPropertiesFactory__sv_instance int64 = 0
func BuildingPropertiesFactory__sget_instance() int64 {
    BuildingPropertiesFactory__clinit()
    return BuildingPropertiesFactory__sv_instance
    return 0
}
func BuildingPropertiesFactory__sset_instance(v int64) int64 {
    BuildingPropertiesFactory__clinit()
    BuildingPropertiesFactory__sv_instance = v
    return v
    return 0
}
func BuildingPropertiesFactory__clinit() int64 {
    if (BuildingPropertiesFactory__sinit != 0) {
        return 0
    }
    BuildingPropertiesFactory__sinit = 1
    Object__clinit()
    BuildingPropertiesFactory__sv_instance = BuildingPropertiesFactory__new_0()
    return 0
    return 0
}
func BuildingPropertiesFactory__initFields(this int64) int64 {
    BuildingPropertiesFactory__uset_damageFloatersPaintableInterface(this, NullPaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BuildingPropertiesFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BuildingPropertiesFactory__initFields(this)
    return 0
}
func BuildingPropertiesFactory__new_0() int64 {
    BuildingPropertiesFactory__clinit()
    var this int64 = jnew(jcid_BuildingPropertiesFactory, jsize_BuildingPropertiesFactory)
    _ = this
    BuildingPropertiesFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BuildingPropertiesFactory__s_getInstance_0() int64 {
    BuildingPropertiesFactory__clinit()
        return BuildingPropertiesFactory__sget_instance()
    return 0
    return 0
}
func BuildingPropertiesFactory__m_getEfficiencyPerLevel_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        return ji(jidiv(10000, jm_getMaxLevel_0(l_buildingLayer)) + jirem(10000, jm_getMaxLevel_0(l_buildingLayer)))
    return 0
    return 0
}
func BuildingPropertiesFactory__m_getDamageFloaters_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        var l_damageFloaters int64 = DamageFloaters__s_getInstance_0()
        _ = l_damageFloaters
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_DAMAGE_FLOATERS(GameFeatureFactory__s_getInstance_0()))) {
            l_damageFloaters = PtsDamageFloaters__new_1(l_buildingLayer)
            if (jexc != 0) {
    return 0
    }
            BuildingPropertiesFactory__uset_damageFloatersPaintableInterface(this, l_damageFloaters)
        } else {
            l_damageFloaters = DamageFloaters__new_0()
            if (jexc != 0) {
    return 0
    }
        }
        return l_damageFloaters
    return 0
    return 0
}
func BuildingPropertiesFactory__m_getHealthBar_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        var l_healthBar int64 = NullPaintable__s_getInstance_0()
        _ = l_healthBar
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_HEALTH_BARS(GameFeatureFactory__s_getInstance_0()))) {
            l_healthBar = HealthBar__new_4(l_buildingLayer, jm_getHealthInterface_0(l_buildingLayer), HealthBarTwodAnimation__new_2(l_buildingLayer, jgetf_BOTTOMLEFT(BasicHudFactory__s_getInstance_0())), (-1))
            if (jexc != 0) {
    return 0
    }
        }
        return l_healthBar
    return 0
    return 0
}
func BuildingPropertiesFactory__m_getHashtable_0(this int64) int64 {
        return jm_createHashtable_0(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func BuildingPropertiesFactory__m_getTrackingEvent_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        return TrackingEvent__new_1(l_buildingLayer)
    return 0
    return 0
}

