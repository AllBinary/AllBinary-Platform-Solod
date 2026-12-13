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
// jpackage org.allbinary.logic.system.os

// jclass OperatingSystems extends Object
// jfield OperatingSystems LINUX WINDOWS SOLARIS WINDOWS2000 WINDOWS_NT WINDOWS_10 WINDOWS_11 WINDOWS_VISTA WINDOWS_XP ANDROID HARMONY unknownSpecificOSAllowed
var OperatingSystems__sinit int64 = 0
var OperatingSystems__sv_instance int64 = 0
func OperatingSystems__sget_instance() int64 {
    OperatingSystems__clinit()
    return OperatingSystems__sv_instance
    return 0
}
func OperatingSystems__sset_instance(v int64) int64 {
    OperatingSystems__clinit()
    OperatingSystems__sv_instance = v
    return v
    return 0
}
func OperatingSystems__clinit() int64 {
    if (OperatingSystems__sinit != 0) {
        return 0
    }
    OperatingSystems__sinit = 1
    Object__clinit()
    OperatingSystems__sv_instance = OperatingSystems__new_0()
    return 0
    return 0
}
func OperatingSystems__initFields(this int64) int64 {
    OperatingSystems__uset_LINUX(this, jr_literal(&jls_1a6bfe02abca, "Linux"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS(this, jr_literal(&jls_028435cf65d9, "Windows"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_SOLARIS(this, jr_literal(&jls_498f264f9997, "Solaris"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS2000(this, jr_literal(&jls_5b4b0beaed77, "Windows 2000"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS_NT(this, jr_literal(&jls_68f4c7c91288, "Windows NT"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS_10(this, jr_literal(&jls_4b74a36d222e, "Windows 10"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS_11(this, jr_literal(&jls_f3a76e10d9cd, "Windows 11"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS_VISTA(this, jr_literal(&jls_352f68feccdf, "Windows Vista"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_WINDOWS_XP(this, jr_literal(&jls_480de0ba1881, "Windows XP"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_ANDROID(this, OperatingSystems__uget_LINUX(this))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_HARMONY(this, jr_literal(&jls_3190dd179610, "HarmonyOS"))
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__uset_unknownSpecificOSAllowed(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OperatingSystems__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OperatingSystems__initFields(this)
    return 0
    return 0
}
func OperatingSystems__new_0() int64 {
    OperatingSystems__clinit()
    var this int64 = jnew(jcid_OperatingSystems, jsize_OperatingSystems)
    _ = this
    OperatingSystems__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OperatingSystems__m_isUnknownSpecificOSAllowed_0(this int64) int64 {
        return OperatingSystems__uget_unknownSpecificOSAllowed(this)
    return 0
    return 0
}
func OperatingSystems__m_setUnknownSpecificOSAllowed_1__pZ(this int64, p_aUnknownSpecificOSAllowed int64) int64 {
    var l_aUnknownSpecificOSAllowed int64 = p_aUnknownSpecificOSAllowed
    _ = l_aUnknownSpecificOSAllowed
        OperatingSystems__uset_unknownSpecificOSAllowed(this, l_aUnknownSpecificOSAllowed)
    return 0
    return 0
}
func OperatingSystems__s_getInstance_0() int64 {
    OperatingSystems__clinit()
        return OperatingSystems__sget_instance()
    return 0
    return 0
}
var jls_1a6bfe02abca int64 = 0
var jls_028435cf65d9 int64 = 0
var jls_498f264f9997 int64 = 0
var jls_5b4b0beaed77 int64 = 0
var jls_68f4c7c91288 int64 = 0
var jls_4b74a36d222e int64 = 0
var jls_f3a76e10d9cd int64 = 0
var jls_352f68feccdf int64 = 0
var jls_480de0ba1881 int64 = 0
var jls_3190dd179610 int64 = 0

