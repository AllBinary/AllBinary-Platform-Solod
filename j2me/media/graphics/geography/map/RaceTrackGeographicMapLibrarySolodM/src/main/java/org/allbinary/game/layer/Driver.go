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

// jclass Driver extends Object
// jfield Driver turnSpeed trackPathSelectionSkill aggression
var Driver__sinit int64 = 0
var Driver__sv_NULL_DRIVER int64 = 0
func Driver__sget_NULL_DRIVER() int64 {
    Driver__clinit()
    return Driver__sv_NULL_DRIVER
    return 0
}
func Driver__sset_NULL_DRIVER(v int64) int64 {
    Driver__clinit()
    Driver__sv_NULL_DRIVER = v
    return v
    return 0
}
func Driver__clinit() int64 {
    if (Driver__sinit != 0) {
        return 0
    }
    Driver__sinit = 1
    Object__clinit()
    Driver__sv_NULL_DRIVER = Driver__new_3(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0), jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0), Aggression__new_3(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0), jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0), jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0)))
    return 0
    return 0
}
func Driver__initFields(this int64) int64 {
    Driver__uset_turnSpeed(this, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0))
    if (jexc != 0) {
        return 0
    }
    Driver__uset_trackPathSelectionSkill(this, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Driver__init_3(this int64, p_turnSpeed int64, p_trackPathSelectionSkill int64, p_aggression int64) int64 {
    var l_turnSpeed int64 = p_turnSpeed
    _ = l_turnSpeed
    var l_trackPathSelectionSkill int64 = p_trackPathSelectionSkill
    _ = l_trackPathSelectionSkill
    var l_aggression int64 = p_aggression
    _ = l_aggression
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Driver__initFields(this)
        jm_setTurnSpeed_1__hO__xInteger(this, l_turnSpeed)
        if (jexc != 0) {
    return 0
    }
        jm_setTrackPathSelectionSkill_1__hO__xInteger(this, l_trackPathSelectionSkill)
        if (jexc != 0) {
    return 0
    }
        Driver__uset_aggression(this, l_aggression)
    return 0
    return 0
}
func Driver__new_3(p_turnSpeed int64, p_trackPathSelectionSkill int64, p_aggression int64) int64 {
    Driver__clinit()
    var this int64 = jnew(jcid_Driver, jsize_Driver)
    _ = this
    Driver__init_3(this, p_turnSpeed, p_trackPathSelectionSkill, p_aggression)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Driver__m_getTurnSpeed_0(this int64) int64 {
        return Driver__uget_turnSpeed(this)
    return 0
    return 0
}
func Driver__m_setTurnSpeed_1__pO(this int64, p_turnSpeed int64) int64 {
    var l_turnSpeed int64 = p_turnSpeed
    _ = l_turnSpeed
        Driver__uset_turnSpeed(this, l_turnSpeed)
    return 0
    return 0
}
func Driver__m_getTrackPathSelectionSkill_0(this int64) int64 {
        return Driver__uget_trackPathSelectionSkill(this)
    return 0
    return 0
}
func Driver__m_setTrackPathSelectionSkill_1__pO(this int64, p_trackPathSelectionSkill int64) int64 {
    var l_trackPathSelectionSkill int64 = p_trackPathSelectionSkill
    _ = l_trackPathSelectionSkill
        Driver__uset_trackPathSelectionSkill(this, l_trackPathSelectionSkill)
    return 0
    return 0
}
func Driver__m_getAggression_0(this int64) int64 {
        return Driver__uget_aggression(this)
    return 0
    return 0
}
func Driver__m_setAggression_1__pO(this int64, p_aggression int64) int64 {
    var l_aggression int64 = p_aggression
    _ = l_aggression
        Driver__uset_aggression(this, l_aggression)
    return 0
    return 0
}

