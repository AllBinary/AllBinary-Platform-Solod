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

// jclass AbeClientInformation extends ClientInformation
// jfield AbeClientInformation logUtil
var AbeClientInformation__sinit int64 = 0
func AbeClientInformation__clinit() int64 {
    if (AbeClientInformation__sinit != 0) {
        return 0
    }
    AbeClientInformation__sinit = 1
    ClientInformation__clinit()
    return 0
    return 0
}
func AbeClientInformation__initFields(this int64) int64 {
    AbeClientInformation__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbeClientInformation__init_4(this int64, p_name int64, p_version int64, p_specialName int64, p_shortName int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_version int64 = p_version
    _ = l_version
    var l_specialName int64 = p_specialName
    _ = l_specialName
    var l_shortName int64 = p_shortName
    _ = l_shortName
        ClientInformation__init_4(this, l_name, l_version, l_specialName, l_shortName)
        if (jexc != 0) {
    return 0
    }
        AbeClientInformation__initFields(this)
    return 0
    return 0
}
func AbeClientInformation__new_4(p_name int64, p_version int64, p_specialName int64, p_shortName int64) int64 {
    AbeClientInformation__clinit()
    var this int64 = jnew(jcid_AbeClientInformation, jsize_AbeClientInformation)
    _ = this
    AbeClientInformation__init_4(this, p_name, p_version, p_specialName, p_shortName)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AbeClientInformation__m_init_0(this int64) int64 {
        for {
            jm_setOperatingSystemInterface_1__hU(this, jm_getOperatingSystemInstance_0(OperatingSystemFactory__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            var l_licenseInitInfo int64 = jm_read_0(LicenseInitInfoUtil__s_getInstance_0())
            _ = l_licenseInitInfo
            if (jexc != 0) {
    break
    }
            jm_setLicenseId_1__hS(this, jm_getLicenseId_0(l_licenseInitInfo))
            if (jexc != 0) {
    break
    }
            jm_setLicenseServers_1__hU(this, jm_getServerList_0(l_licenseInitInfo))
            if (jexc != 0) {
    break
    }
            var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
            _ = l_stringValidationUtil
            if (jexc != 0) {
    break
    }
            if jt(jm_isEmpty_1__hU(l_stringValidationUtil, jm_getLicenseId_0(this))) {
                var l_NONE int64 = jr_literal(&jls_f32f7e837af3, "No License Id")
                _ = l_NONE
                jm_setLicenseId_1__hS(this, l_NONE)
                if (jexc != 0) {
    break
    }
            }
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    break
    }
            PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hU(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_bd46a6e22cd0, "Special Name: ")), jm_getSpecialName_0(this))), this, jgetf_CONSTRUCTOR(l_commonStrings))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_logUtil int64 = LogUtil__s_getInstance_0()
            _ = l_logUtil
            if (jexc != 0) {
    return 0
    }
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_f32f7e837af3 int64 = 0
var jls_bd46a6e22cd0 int64 = 0

