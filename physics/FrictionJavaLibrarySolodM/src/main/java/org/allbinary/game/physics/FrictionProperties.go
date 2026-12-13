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
// jpackage org.allbinary.game.physics

// jclass FrictionProperties extends Object
var FrictionProperties__sinit int64 = 0
func FrictionProperties__clinit() int64 {
    if (FrictionProperties__sinit != 0) {
        return 0
    }
    FrictionProperties__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func FrictionProperties__initFields(this int64) int64 {
    return 0
    return 0
}
func FrictionProperties__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FrictionProperties__initFields(this)
    return 0
    return 0
}
func FrictionProperties__new_0() int64 {
    FrictionProperties__clinit()
    var this int64 = jnew(jcid_FrictionProperties, jsize_FrictionProperties)
    _ = this
    FrictionProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FrictionProperties__m_friction_2__pOI(this int64, p_velocityProperties int64, p_nominator int64) int64 {
    var l_velocityProperties int64 = p_velocityProperties
    _ = l_velocityProperties
    var l_nominator int64 = p_nominator
    _ = l_nominator
        jm_reduce_3__hOII__xVelocityProperties_int_int(DragVelocityBehavior__sget_instance(), l_velocityProperties, l_nominator, FrictionData__s_getFrictionDenominator_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

