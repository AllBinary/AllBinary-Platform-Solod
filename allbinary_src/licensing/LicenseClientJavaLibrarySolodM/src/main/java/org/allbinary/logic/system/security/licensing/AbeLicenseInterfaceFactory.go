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
// jpackage org.allbinary.logic.system.security.licensing
// jclass AbeLicenseInterfaceFactory extends Object
// jfield AbeLicenseInterfaceFactory logUtil commonStrings time check checkPeriod abeLicenseInterface
var AbeLicenseInterfaceFactory__sinit int64 = 0
var AbeLicenseInterfaceFactory__sv_SINGLETON int64 = 0
func AbeLicenseInterfaceFactory__sget_SINGLETON() int64 {
	AbeLicenseInterfaceFactory__clinit()
	return AbeLicenseInterfaceFactory__sv_SINGLETON
	return 0
}
func AbeLicenseInterfaceFactory__sset_SINGLETON(v int64) int64 {
	AbeLicenseInterfaceFactory__clinit()
	AbeLicenseInterfaceFactory__sv_SINGLETON = v
	return v
	return 0
}
func AbeLicenseInterfaceFactory__clinit() int64 {
	if (AbeLicenseInterfaceFactory__sinit != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__sinit = 1
	Object__clinit()
	AbeLicenseInterfaceFactory__sv_SINGLETON = AbeLicenseInterfaceFactory__new_0()
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__initFields(this int64) int64 {
	AbeLicenseInterfaceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__uset_time(this, 0)
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__uset_check(this, 0)
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__uset_checkPeriod(this, 36000000)
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__uset_abeLicenseInterface(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__s_getInstance_0() int64 {
	AbeLicenseInterfaceFactory__clinit()
	return AbeLicenseInterfaceFactory__sget_SINGLETON()
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbeLicenseInterfaceFactory__initFields(this)
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__new_0() int64 {
	AbeLicenseInterfaceFactory__clinit()
	var this int64 = jnew(jcid_AbeLicenseInterfaceFactory, jsize_AbeLicenseInterfaceFactory)
	_ = this
	AbeLicenseInterfaceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbeLicenseInterfaceFactory__m_getLicenseInstance_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	if jt(AbeLicenseInterfaceFactory__u_isTimeToGetKey_0(this)) {
		return jm_get_1__hO(this, l_abeClientInformation)
	} else {
		return AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this)
	}
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__m_get_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	for {
		jm_putF_3__hSOS(AbeLicenseInterfaceFactory__uget_logUtil(this), jr_literal(&jls_2f1af3866a9e, "Getting Keys"), this, jgetf_GET(AbeLicenseInterfaceFactory__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		AbeLicenseInterfaceFactory__uset_abeLicenseInterface(this, AbeNoLicense__s_getInstance_0())
		if (jexc != 0) {
			break
		}
		var l_licenseClient int64 = AbeLicenseClient__new_0()
		_ = l_licenseClient
		if (jexc != 0) {
			break
		}
		AbeLicenseInterfaceFactory__uset_abeLicenseInterface(this, jm_get_1__hO(l_licenseClient, l_abeClientInformation))
		if (jexc != 0) {
			break
		}
		if jt(jb((AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this) != 0))) {
			jm_putF_3__hSOS(AbeLicenseInterfaceFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_cb8e1ce9894c, "Default Key: "), jm_getKey_1__hS(AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this), jgetf_KEY(AbeClientInformationData__s_getInstance_0()))), this, jgetf_GET(AbeLicenseInterfaceFactory__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_IOException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbeLicenseInterfaceFactory__uget_logUtil(this), jr_literal(&jls_02f17ade58e9, "Licensing IO Error"), this, jgetf_GET(AbeLicenseInterfaceFactory__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(LicensingException__new_1(jr_literal(&jls_9639a2c48701, "License Server Connection Error")))
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbeLicenseInterfaceFactory__uget_logUtil(this), jr_literal(&jls_139042fd99ab, "Licensing Failure"), this, jgetf_GET(AbeLicenseInterfaceFactory__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(LicensingException__new_1(jr_concat(jr_literal(&jls_2986d6e3330a, "Unknown License Failure: "), jr_classNameOf(this))))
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
func AbeLicenseInterfaceFactory__m_isTimeToGetKey_0(this int64) int64 {
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_currentTime int64 = jm_getTimeInMillis_0(l_calendar)
	_ = l_currentTime
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((jt(jb((jt(jb((jt(jb((AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this) == 0))) || jt(jb((AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this) == AbeNoLicense__s_getInstance_0())))))) || jt(jnot(jm_hasKey_0(AbeLicenseInterfaceFactory__uget_abeLicenseInterface(this))))))) || jt(AbeLicenseInterfaceFactory__u_isCheck_0(this))))) || jt(jb((jlsub(l_currentTime, AbeLicenseInterfaceFactory__uget_checkPeriod(this)) > AbeLicenseInterfaceFactory__uget_time(this))))))) {
		AbeLicenseInterfaceFactory__uset_abeLicenseInterface(this, 0)
		AbeLicenseInterfaceFactory__uset_time(this, l_currentTime)
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__m_setCheck_1__pZ(this int64, p_check int64) int64 {
	var l_check int64 = p_check
	_ = l_check
	AbeLicenseInterfaceFactory__uset_check(this, l_check)
	return 0
	return 0
}
func AbeLicenseInterfaceFactory__m_isCheck_0(this int64) int64 {
	return AbeLicenseInterfaceFactory__uget_check(this)
	return 0
	return 0
}
var jls_2f1af3866a9e int64 = 0
var jls_cb8e1ce9894c int64 = 0
var jls_02f17ade58e9 int64 = 0
var jls_9639a2c48701 int64 = 0
var jls_139042fd99ab int64 = 0
var jls_2986d6e3330a int64 = 0

