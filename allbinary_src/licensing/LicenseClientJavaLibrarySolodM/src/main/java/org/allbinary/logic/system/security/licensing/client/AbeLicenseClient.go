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
// jpackage org.allbinary.logic.system.security.licensing.client
// jclass AbeLicenseClient extends Object
// jfield AbeLicenseClient logUtil commonStrings MINSERVERS
var AbeLicenseClient__sinit int64 = 0
func AbeLicenseClient__clinit() int64 {
	if (AbeLicenseClient__sinit != 0) {
		return 0
	}
	AbeLicenseClient__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbeLicenseClient__initFields(this int64) int64 {
	AbeLicenseClient__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeLicenseClient__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbeLicenseClient__uset_MINSERVERS(this, 3)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeLicenseClient__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbeLicenseClient__initFields(this)
	return 0
	return 0
}
func AbeLicenseClient__new_0() int64 {
	AbeLicenseClient__clinit()
	var this int64 = jnew(jcid_AbeLicenseClient, jsize_AbeLicenseClient)
	_ = this
	AbeLicenseClient__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbeLicenseClient__m_get_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	for {
		jm_putF_3__hSOS(AbeLicenseClient__uget_logUtil(this), jgetf_START(AbeLicenseClient__uget_commonStrings(this)), this, jgetf_GET(AbeLicenseClient__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		var l_xmlRpcAbeLicenseClient int64 = XmlRpcAbeLicenseRetrievalClient__new_1(l_abeClientInformation)
		_ = l_xmlRpcAbeLicenseClient
		if (jexc != 0) {
			break
		}
		var l_abeLicenseInterface int64 = jm_get_1__hN(l_xmlRpcAbeLicenseClient, 0)
		_ = l_abeLicenseInterface
		if (jexc != 0) {
			break
		}
		var l_licenseId int64 = jm_getLicenseId_0(l_abeLicenseInterface)
		_ = l_licenseId
		if (jexc != 0) {
			break
		}
		var l_servers int64 = jm_getServers_0(l_abeLicenseInterface)
		_ = l_servers
		if (jexc != 0) {
			break
		}
		var l_isNewLicenseId int64 = 0
		_ = l_isNewLicenseId
		var l_isBetterServerList int64 = 0
		_ = l_isBetterServerList
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jm_isEmpty_1__hS(l_stringValidationUtil, jm_getLicenseId_0(l_abeClientInformation))) && jt(jnot(jm_isSameId_1__hS(l_abeClientInformation, l_licenseId)))))) {
			l_isNewLicenseId = 1
		}
		if jt(jb((jt(jb((jm_size_0(l_servers) >= AbeLicenseClient__uget_MINSERVERS(this)))) && jt(jm_isLargerOrDifferentServerList_1__hO(l_abeClientInformation, l_servers))))) {
			l_isBetterServerList = 1
		}
		if jt(jb((jt(l_isBetterServerList) || jt(l_isNewLicenseId)))) {
			var l_initInfo int64 = jm_read_0(LicenseInitInfoUtil__s_getInstance_0())
			_ = l_initInfo
			if (jexc != 0) {
				break
			}
			jm_setLicenseId_1__hS(l_initInfo, l_licenseId)
			if (jexc != 0) {
				break
			}
			jm_setServerList_1__hO(l_initInfo, l_servers)
			if (jexc != 0) {
				break
			}
			jm_write_1__hO(LicenseInitInfoUtil__s_getInstance_0(), l_initInfo)
			if (jexc != 0) {
				break
			}
			jm_init_0(l_abeClientInformation)
			if (jexc != 0) {
				break
			}
		}
		jm_putF_3__hSOS(AbeLicenseClient__uget_logUtil(this), jgetf_END(AbeLicenseClient__uget_commonStrings(this)), this, jgetf_GET(AbeLicenseClient__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		return l_abeLicenseInterface
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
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

