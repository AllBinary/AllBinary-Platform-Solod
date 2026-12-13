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

// jclass LicenseUtil extends Object
var LicenseUtil__sinit int64 = 0
var LicenseUtil__sv_instance int64 = 0
func LicenseUtil__sget_instance() int64 {
    LicenseUtil__clinit()
    return LicenseUtil__sv_instance
    return 0
}
func LicenseUtil__sset_instance(v int64) int64 {
    LicenseUtil__clinit()
    LicenseUtil__sv_instance = v
    return v
    return 0
}
func LicenseUtil__clinit() int64 {
    if (LicenseUtil__sinit != 0) {
        return 0
    }
    LicenseUtil__sinit = 1
    Object__clinit()
    LicenseUtil__sv_instance = LicenseUtil__new_0()
    return 0
    return 0
}
func LicenseUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func LicenseUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LicenseUtil__initFields(this)
    return 0
}
func LicenseUtil__new_0() int64 {
    LicenseUtil__clinit()
    var this int64 = jnew(jcid_LicenseUtil, jsize_LicenseUtil)
    _ = this
    LicenseUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LicenseUtil__s_getInstance_0() int64 {
    LicenseUtil__clinit()
        return LicenseUtil__sget_instance()
    return 0
    return 0
}
func LicenseUtil__m_init_0(this int64) int64 {
    return 0
    return 0
}
func LicenseUtil__m_isRunning_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func LicenseUtil__m_setRunning_1__pZ(this int64, p_running int64) int64 {
    var l_running int64 = p_running
    _ = l_running
    return 0
    return 0
}
func LicenseUtil__m_shouldWait_1__pO(this int64, p_commandListener int64) int64 {
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
        return jm_isRunning_0(this)
    return 0
    return 0
}

