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

// jclass LicenseStrings extends Object
// jfield LicenseStrings LOCKED
var LicenseStrings__sinit int64 = 0
var LicenseStrings__sv_instance int64 = 0
func LicenseStrings__sget_instance() int64 {
    LicenseStrings__clinit()
    return LicenseStrings__sv_instance
    return 0
}
func LicenseStrings__sset_instance(v int64) int64 {
    LicenseStrings__clinit()
    LicenseStrings__sv_instance = v
    return v
    return 0
}
func LicenseStrings__clinit() int64 {
    if (LicenseStrings__sinit != 0) {
        return 0
    }
    LicenseStrings__sinit = 1
    Object__clinit()
    LicenseStrings__sv_instance = LicenseStrings__new_0()
    return 0
    return 0
}
func LicenseStrings__initFields(this int64) int64 {
    LicenseStrings__uset_LOCKED(this, jr_literal(&jls_fd297db7be52, "Demo Locked Feature"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LicenseStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LicenseStrings__initFields(this)
    return 0
}
func LicenseStrings__new_0() int64 {
    LicenseStrings__clinit()
    var this int64 = jnew(jcid_LicenseStrings, jsize_LicenseStrings)
    _ = this
    LicenseStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LicenseStrings__s_getInstance_0() int64 {
    LicenseStrings__clinit()
        return LicenseStrings__sget_instance()
    return 0
    return 0
}
var jls_fd297db7be52 int64 = 0

