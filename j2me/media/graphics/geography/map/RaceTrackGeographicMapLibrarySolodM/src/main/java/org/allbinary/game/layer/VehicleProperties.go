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
// jpackage org.allbinary.game.layer

// jclass VehicleProperties extends Object
// jfield VehicleProperties velocityProperties vehicleFrictionProperties
var VehicleProperties__sinit int64 = 0
func VehicleProperties__clinit() int64 {
    if (VehicleProperties__sinit != 0) {
        return 0
    }
    VehicleProperties__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func VehicleProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func VehicleProperties__init_2(this int64, p_velocityProperties int64, p_vehicleFrictionProperties int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_vehicleFrictionProperties int64 = p_vehicleFrictionProperties
    _ = l_vehicleFrictionProperties
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VehicleProperties__initFields(this)
        VehicleProperties__uset_velocityProperties(this, l_velocityProperties)
        VehicleProperties__uset_vehicleFrictionProperties(this, l_vehicleFrictionProperties)
    return 0
    return 0
}
func VehicleProperties__new_2(p_velocityProperties int64, p_vehicleFrictionProperties int64) int64 {
    VehicleProperties__clinit()
    var this int64 = jnew(jcid_VehicleProperties, jsize_VehicleProperties)
    _ = this
    VehicleProperties__init_2(this, p_velocityProperties, p_vehicleFrictionProperties)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VehicleProperties__m_getVehicleFrictionProperties_0(this int64) int64 {
        return VehicleProperties__uget_vehicleFrictionProperties(this)
    return 0
    return 0
}
func VehicleProperties__m_setVehicleFrictionProperties_1__pO(this int64, p_vehicleFrictionProperties int64) int64 {
    var l_vehicleFrictionProperties int64 = p_vehicleFrictionProperties
    _ = l_vehicleFrictionProperties
        VehicleProperties__uset_vehicleFrictionProperties(this, l_vehicleFrictionProperties)
    return 0
    return 0
}
func VehicleProperties__m_getVelocityProperties_0(this int64) int64 {
        return VehicleProperties__uget_velocityProperties(this)
    return 0
    return 0
}

