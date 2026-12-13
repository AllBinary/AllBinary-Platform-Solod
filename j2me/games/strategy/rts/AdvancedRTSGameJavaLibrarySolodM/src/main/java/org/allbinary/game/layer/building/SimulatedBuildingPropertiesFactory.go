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

// jclass SimulatedBuildingPropertiesFactory extends BuildingPropertiesFactory
var SimulatedBuildingPropertiesFactory__sinit int64 = 0
var SimulatedBuildingPropertiesFactory__sv_instanceC int64 = 0
func SimulatedBuildingPropertiesFactory__sget_instanceC() int64 {
    SimulatedBuildingPropertiesFactory__clinit()
    return SimulatedBuildingPropertiesFactory__sv_instanceC
    return 0
}
func SimulatedBuildingPropertiesFactory__sset_instanceC(v int64) int64 {
    SimulatedBuildingPropertiesFactory__clinit()
    SimulatedBuildingPropertiesFactory__sv_instanceC = v
    return v
    return 0
}
func SimulatedBuildingPropertiesFactory__clinit() int64 {
    if (SimulatedBuildingPropertiesFactory__sinit != 0) {
        return 0
    }
    SimulatedBuildingPropertiesFactory__sinit = 1
    BuildingPropertiesFactory__clinit()
    SimulatedBuildingPropertiesFactory__sv_instanceC = SimulatedBuildingPropertiesFactory__new_0()
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__init_0(this int64) int64 {
    BuildingPropertiesFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimulatedBuildingPropertiesFactory__initFields(this)
    return 0
}
func SimulatedBuildingPropertiesFactory__new_0() int64 {
    SimulatedBuildingPropertiesFactory__clinit()
    var this int64 = jnew(jcid_SimulatedBuildingPropertiesFactory, jsize_SimulatedBuildingPropertiesFactory)
    _ = this
    SimulatedBuildingPropertiesFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimulatedBuildingPropertiesFactory__s_getInstance_0() int64 {
    SimulatedBuildingPropertiesFactory__clinit()
        return SimulatedBuildingPropertiesFactory__sget_instanceC()
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__m_getEfficiencyPerLevel_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        return 0
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__m_getDamageFloaters_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        var l_damageFloaters int64 = DamageFloaters__s_getInstance_0()
        _ = l_damageFloaters
        if (jexc != 0) {
    return 0
    }
        SimulatedBuildingPropertiesFactory__uset_damageFloatersPaintableInterface(this, l_damageFloaters)
        return l_damageFloaters
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__m_getHealthBar_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        return NullPaintable__s_getInstance_0()
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__m_getHashtable_0(this int64) int64 {
        return jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func SimulatedBuildingPropertiesFactory__m_getTrackingEvent_1__pO(this int64, p_buildingLayer int64) int64 {
    var l_buildingLayer int64 = p_buildingLayer
    _ = l_buildingLayer
        return TrackingEvent__new_1(TrackingEventHandler__s_getInstance_0())
    return 0
    return 0
}

