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

// jclass VehicleFrictionProperties extends FrictionProperties
// jfield VehicleFrictionProperties TIRE_FRICTION_NOMINATOR BRAKE_FRICTION_NOMINATOR AIR_FRICTION_NOMINATOR CRASH_FRICTION_NOMINATOR
var VehicleFrictionProperties__sinit int64 = 0
func VehicleFrictionProperties__clinit() int64 {
    if (VehicleFrictionProperties__sinit != 0) {
        return 0
    }
    VehicleFrictionProperties__sinit = 1
    FrictionProperties__clinit()
    return 0
    return 0
}
func VehicleFrictionProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func VehicleFrictionProperties__init_4(this int64, p_tireFriction int64, p_brakeFriction int64, p_airFriction int64, p_crashFriction int64) int64 {
    var l_tireFriction int64 = p_tireFriction
    _ = l_tireFriction
    var l_brakeFriction int64 = p_brakeFriction
    _ = l_brakeFriction
    var l_airFriction int64 = p_airFriction
    _ = l_airFriction
    var l_crashFriction int64 = p_crashFriction
    _ = l_crashFriction
    FrictionProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VehicleFrictionProperties__initFields(this)
        VehicleFrictionProperties__uset_TIRE_FRICTION_NOMINATOR(this, ji(FrictionData__s_getFrictionDenominator_0() - l_tireFriction))
        if (jexc != 0) {
    return 0
    }
        VehicleFrictionProperties__uset_BRAKE_FRICTION_NOMINATOR(this, ji(FrictionData__s_getFrictionDenominator_0() - l_brakeFriction))
        if (jexc != 0) {
    return 0
    }
        VehicleFrictionProperties__uset_AIR_FRICTION_NOMINATOR(this, ji(FrictionData__s_getFrictionDenominator_0() - l_airFriction))
        if (jexc != 0) {
    return 0
    }
        VehicleFrictionProperties__uset_CRASH_FRICTION_NOMINATOR(this, ji(FrictionData__s_getFrictionDenominator_0() - l_crashFriction))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VehicleFrictionProperties__new_4(p_tireFriction int64, p_brakeFriction int64, p_airFriction int64, p_crashFriction int64) int64 {
    VehicleFrictionProperties__clinit()
    var this int64 = jnew(jcid_VehicleFrictionProperties, jsize_VehicleFrictionProperties)
    _ = this
    VehicleFrictionProperties__init_4(this, p_tireFriction, p_brakeFriction, p_airFriction, p_crashFriction)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VehicleFrictionProperties__m_getTireFrictionNominator_0(this int64) int64 {
        return VehicleFrictionProperties__uget_TIRE_FRICTION_NOMINATOR(this)
    return 0
    return 0
}
func VehicleFrictionProperties__m_getBrakeFrictionNominator_0(this int64) int64 {
        return VehicleFrictionProperties__uget_BRAKE_FRICTION_NOMINATOR(this)
    return 0
    return 0
}
func VehicleFrictionProperties__m_getAirFrictionNominator_0(this int64) int64 {
        return VehicleFrictionProperties__uget_AIR_FRICTION_NOMINATOR(this)
    return 0
    return 0
}
func VehicleFrictionProperties__m_getCrashFrictionNominator_0(this int64) int64 {
        return VehicleFrictionProperties__uget_CRASH_FRICTION_NOMINATOR(this)
    return 0
    return 0
}

