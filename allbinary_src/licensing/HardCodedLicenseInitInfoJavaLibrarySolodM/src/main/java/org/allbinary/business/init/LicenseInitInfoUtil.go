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
// jpackage org.allbinary.business.init

// jclass LicenseInitInfoUtil extends Object
// jfield LicenseInitInfoUtil INITFILENAME ABOUT PRIVACY_POLICY OFFICIAL_ALLBINARY_SERVICES_SERVER
var LicenseInitInfoUtil__sinit int64 = 0
var LicenseInitInfoUtil__sv_instance int64 = 0
func LicenseInitInfoUtil__sget_instance() int64 {
    LicenseInitInfoUtil__clinit()
    return LicenseInitInfoUtil__sv_instance
    return 0
}
func LicenseInitInfoUtil__sset_instance(v int64) int64 {
    LicenseInitInfoUtil__clinit()
    LicenseInitInfoUtil__sv_instance = v
    return v
    return 0
}
func LicenseInitInfoUtil__clinit() int64 {
    if (LicenseInitInfoUtil__sinit != 0) {
        return 0
    }
    LicenseInitInfoUtil__sinit = 1
    Object__clinit()
    LicenseInitInfoUtil__sv_instance = LicenseInitInfoUtil__new_0()
    return 0
    return 0
}
func LicenseInitInfoUtil__initFields(this int64) int64 {
    LicenseInitInfoUtil__uset_INITFILENAME(this, jr_literal(&jls_f113791e5462, "licenseinitdata.dat"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_ABOUT(this, jr_literal(&jls_246a9c311fac, "about"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_PRIVACY_POLICY(this, jr_literal(&jls_39b13cb904a5, "privacy_policy"))
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__uset_OFFICIAL_ALLBINARY_SERVICES_SERVER(this, jr_literal(&jls_72ac1107bf6d, "https://services.allbinary.com/LicServ/serverssl.php"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LicenseInitInfoUtil__s_getInstance_0() int64 {
    LicenseInitInfoUtil__clinit()
        return LicenseInitInfoUtil__sget_instance()
    return 0
    return 0
}
func LicenseInitInfoUtil__m_setFilePath_1__pS(this int64, p_filePath int64) int64 {
    var l_filePath int64 = p_filePath
    _ = l_filePath
    return 0
    return 0
}
func LicenseInitInfoUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LicenseInitInfoUtil__initFields(this)
    return 0
    return 0
}
func LicenseInitInfoUtil__new_0() int64 {
    LicenseInitInfoUtil__clinit()
    var this int64 = jnew(jcid_LicenseInitInfoUtil, jsize_LicenseInitInfoUtil)
    _ = this
    LicenseInitInfoUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LicenseInitInfoUtil__m_write_1__pO(this int64, p_initData int64) int64 {
    var l_initData int64 = p_initData
    _ = l_initData
    return 0
    return 0
}
func LicenseInitInfoUtil__m_read_0(this int64) int64 {
        return jm_readAgain_1__hI(this, 0)
    return 0
    return 0
}
func LicenseInitInfoUtil__m_readAgain_1__pI(this int64, p_initializeCounter int64) int64 {
    var l_initializeCounter int64 = p_initializeCounter
    _ = l_initializeCounter
        var l_licenseInitInfo int64 = LicenseInitInfo__new_0()
        _ = l_licenseInitInfo
        if (jexc != 0) {
    return 0
    }
        jm_clearServers_0(l_licenseInitInfo)
        if (jexc != 0) {
    return 0
    }
        jm_addServer_1__hS(l_licenseInitInfo, LicenseInitInfoUtil__uget_OFFICIAL_ALLBINARY_SERVICES_SERVER(this))
        if (jexc != 0) {
    return 0
    }
        return l_licenseInitInfo
    return 0
    return 0
}
var jls_f113791e5462 int64 = 0
var jls_246a9c311fac int64 = 0
var jls_39b13cb904a5 int64 = 0
var jls_72ac1107bf6d int64 = 0

