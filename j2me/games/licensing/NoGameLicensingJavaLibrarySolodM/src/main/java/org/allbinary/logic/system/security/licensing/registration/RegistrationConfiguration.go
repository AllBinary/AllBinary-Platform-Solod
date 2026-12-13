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
// jpackage org.allbinary.logic.system.security.licensing.registration

// jclass RegistrationConfiguration extends Object
// jfield RegistrationConfiguration registrationCode NAME
var RegistrationConfiguration__sinit int64 = 0
var RegistrationConfiguration__sv_SINGLETON int64 = 0
func RegistrationConfiguration__sget_SINGLETON() int64 {
    RegistrationConfiguration__clinit()
    return RegistrationConfiguration__sv_SINGLETON
    return 0
}
func RegistrationConfiguration__sset_SINGLETON(v int64) int64 {
    RegistrationConfiguration__clinit()
    RegistrationConfiguration__sv_SINGLETON = v
    return v
    return 0
}
func RegistrationConfiguration__clinit() int64 {
    if (RegistrationConfiguration__sinit != 0) {
        return 0
    }
    RegistrationConfiguration__sinit = 1
    Object__clinit()
    RegistrationConfiguration__sv_SINGLETON = RegistrationConfiguration__new_0()
    return 0
    return 0
}
func RegistrationConfiguration__initFields(this int64) int64 {
    RegistrationConfiguration__uset_registrationCode(this, jr_literal(&jls_794da4057677, "No Registration Code"))
    if (jexc != 0) {
        return 0
    }
    RegistrationConfiguration__uset_NAME(this, jr_literal(&jls_18ecae322f05, "registrationid"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RegistrationConfiguration__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RegistrationConfiguration__initFields(this)
    return 0
    return 0
}
func RegistrationConfiguration__new_0() int64 {
    RegistrationConfiguration__clinit()
    var this int64 = jnew(jcid_RegistrationConfiguration, jsize_RegistrationConfiguration)
    _ = this
    RegistrationConfiguration__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RegistrationConfiguration__s_getInstance_0() int64 {
    RegistrationConfiguration__clinit()
        return RegistrationConfiguration__sget_SINGLETON()
    return 0
    return 0
}
func RegistrationConfiguration__m_read_0(this int64) int64 {
    return 0
    return 0
}
func RegistrationConfiguration__m_write_0(this int64) int64 {
    return 0
    return 0
}
func RegistrationConfiguration__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_append_1(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_2a9fe107c9a2, "Registration Code: ")), jr_strOf(jm_getRegistrationCode_0(this))))
    return 0
    return 0
}
func RegistrationConfiguration__m_setRegistrationCode_1__pS(this int64, p_registrationCode int64) int64 {
    var l_registrationCode int64 = p_registrationCode
    _ = l_registrationCode
        RegistrationConfiguration__uset_registrationCode(this, l_registrationCode)
    return 0
    return 0
}
func RegistrationConfiguration__m_getRegistrationCode_0(this int64) int64 {
        return RegistrationConfiguration__uget_registrationCode(this)
    return 0
    return 0
}
var jls_794da4057677 int64 = 0
var jls_18ecae322f05 int64 = 0
var jls_2a9fe107c9a2 int64 = 0

