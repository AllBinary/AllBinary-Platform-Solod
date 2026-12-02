//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.system.security.licensing.registration
// jclass LicenseRegistrationUtil extends Object
var LicenseRegistrationUtil__sinit int64 = 0
func LicenseRegistrationUtil__clinit() int64 {
	if (LicenseRegistrationUtil__sinit != 0) {
		return 0
	}
	LicenseRegistrationUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LicenseRegistrationUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func LicenseRegistrationUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LicenseRegistrationUtil__initFields(this)
	return 0
	return 0
}
func LicenseRegistrationUtil__new_0() int64 {
	LicenseRegistrationUtil__clinit()
	var this int64 = jnew(jcid_LicenseRegistrationUtil, jsize_LicenseRegistrationUtil)
	_ = this
	LicenseRegistrationUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LicenseRegistrationUtil__s_process_2__pOS(p_abeClientInformation int64, p_registrationId int64) int64 {
	LicenseRegistrationUtil__clinit()
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_registrationId int64 = p_registrationId
	_ = l_registrationId
	for {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSSS(jr_concat(jgetf_START_LABEL(CommonLabels__s_getInstance_0()), jr_literal(&jls_6edfcda4ba22, "License Registration")), jr_literal(&jls_1123d49ff418, "LicenseRegistrationUtil"), jgetf_PROCESS(l_commonStrings))
		if (jexc != 0) {
			break
		}
		var l_registrationConfiguration int64 = RegistrationConfiguration__s_getInstance_0()
		_ = l_registrationConfiguration
		if (jexc != 0) {
			break
		}
		jm_setRegistrationCode_1__hS(l_registrationConfiguration, l_registrationId)
		if (jexc != 0) {
			break
		}
		jm_write_0(l_registrationConfiguration)
		if (jexc != 0) {
			break
		}
		var l_hashtable int64 = jm_toHashtable_0(l_abeClientInformation)
		_ = l_hashtable
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_hashtable, jgetf_NAME(RegistrationConfiguration__s_getInstance_0()), l_registrationId)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_hashtable, jr_literal(&jls_9040ca9bfe0a, "message"), jm_get_0(SpecialMessageUtil__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_get_1__hO(XmlRpcRemoteLicenseRegistrationClient__new_1(l_abeClientInformation), l_hashtable)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		PreLogUtil__s_putOE_4__hSSSU(jr_literal(&jls_8e33c0872d6b, "License Registration Exception"), jr_literal(&jls_1123d49ff418, "LicenseRegistrationUtil"), jr_literal(&jls_6edfcda4ba22, "License Registration"), l_e)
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
var jls_6edfcda4ba22 int64 = 0
var jls_1123d49ff418 int64 = 0
var jls_9040ca9bfe0a int64 = 0
var jls_8e33c0872d6b int64 = 0

