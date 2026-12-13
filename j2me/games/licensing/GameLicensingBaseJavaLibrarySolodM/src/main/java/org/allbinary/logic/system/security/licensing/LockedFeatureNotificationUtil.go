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
// jpackage org.allbinary.logic.system.security.licensing

// jclass LockedFeatureNotificationUtil extends Object
// jfield LockedFeatureNotificationUtil gameNotificationEvent
var LockedFeatureNotificationUtil__sinit int64 = 0
var LockedFeatureNotificationUtil__sv_instance int64 = 0
func LockedFeatureNotificationUtil__sget_instance() int64 {
    LockedFeatureNotificationUtil__clinit()
    return LockedFeatureNotificationUtil__sv_instance
    return 0
}
func LockedFeatureNotificationUtil__sset_instance(v int64) int64 {
    LockedFeatureNotificationUtil__clinit()
    LockedFeatureNotificationUtil__sv_instance = v
    return v
    return 0
}
func LockedFeatureNotificationUtil__clinit() int64 {
    if (LockedFeatureNotificationUtil__sinit != 0) {
        return 0
    }
    LockedFeatureNotificationUtil__sinit = 1
    Object__clinit()
    LockedFeatureNotificationUtil__sv_instance = LockedFeatureNotificationUtil__new_0()
    return 0
    return 0
}
func LockedFeatureNotificationUtil__initFields(this int64) int64 {
    LockedFeatureNotificationUtil__uset_gameNotificationEvent(this, GameNotificationEvent__new_5(this, jgetf_LOCKED(LicenseStrings__s_getInstance_0()), jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 3), jgetf_RED(BasicColorFactory__s_getInstance_0()), jgetf_FALSE(BooleanFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LockedFeatureNotificationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LockedFeatureNotificationUtil__initFields(this)
    return 0
}
func LockedFeatureNotificationUtil__new_0() int64 {
    LockedFeatureNotificationUtil__clinit()
    var this int64 = jnew(jcid_LockedFeatureNotificationUtil, jsize_LockedFeatureNotificationUtil)
    _ = this
    LockedFeatureNotificationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LockedFeatureNotificationUtil__s_getInstance_0() int64 {
    LockedFeatureNotificationUtil__clinit()
        return LockedFeatureNotificationUtil__sget_instance()
    return 0
    return 0
}
func LockedFeatureNotificationUtil__m_fire_0(this int64) int64 {
        jm_add_1__hU(PrimaryPlayerQueueFactory__s_getInstance_0(), ErrorSound__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hO(GameNotificationEventHandler__s_getInstance_0(), LockedFeatureNotificationUtil__uget_gameNotificationEvent(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LockedFeatureNotificationUtil__m_fireWithColor_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        jm_add_1__hU(PrimaryPlayerQueueFactory__s_getInstance_0(), ErrorSound__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        jm_setBasicColorP_1__hO__xBasicColor(LockedFeatureNotificationUtil__uget_gameNotificationEvent(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_fireEvent_1__hO(GameNotificationEventHandler__s_getInstance_0(), LockedFeatureNotificationUtil__uget_gameNotificationEvent(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

