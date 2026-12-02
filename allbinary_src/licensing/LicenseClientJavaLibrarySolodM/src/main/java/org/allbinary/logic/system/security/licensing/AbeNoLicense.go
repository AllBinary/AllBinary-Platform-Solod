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
// jclass AbeNoLicense extends Object implements AbeLicenseInterface
// jfield AbeNoLicense serverVector
var AbeNoLicense__sinit int64 = 0
var AbeNoLicense__sv_abeNoLicense int64 = 0
func AbeNoLicense__sget_abeNoLicense() int64 {
	AbeNoLicense__clinit()
	return AbeNoLicense__sv_abeNoLicense
	return 0
}
func AbeNoLicense__sset_abeNoLicense(v int64) int64 {
	AbeNoLicense__clinit()
	AbeNoLicense__sv_abeNoLicense = v
	return v
	return 0
}
func AbeNoLicense__clinit() int64 {
	if (AbeNoLicense__sinit != 0) {
		return 0
	}
	AbeNoLicense__sinit = 1
	Object__clinit()
	AbeNoLicense__sv_abeNoLicense = AbeNoLicense__new_0()
	return 0
	return 0
}
func AbeNoLicense__initFields(this int64) int64 {
	AbeNoLicense__uset_serverVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeNoLicense__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbeNoLicense__initFields(this)
	return 0
	return 0
}
func AbeNoLicense__new_0() int64 {
	AbeNoLicense__clinit()
	var this int64 = jnew(jcid_AbeNoLicense, jsize_AbeNoLicense)
	_ = this
	AbeNoLicense__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbeNoLicense__s_getInstance_0() int64 {
	AbeNoLicense__clinit()
	return AbeNoLicense__sget_abeNoLicense()
	return 0
	return 0
}
func AbeNoLicense__m_hasKey_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func AbeNoLicense__m_getKey_1__pS(this int64, p_keyName int64) int64 {
	var l_keyName int64 = p_keyName
	_ = l_keyName
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
func AbeNoLicense__m_getLicenseId_0(this int64) int64 {
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
func AbeNoLicense__m_getSpecial_0(this int64) int64 {
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
func AbeNoLicense__m_getServers_0(this int64) int64 {
	return AbeNoLicense__uget_serverVector(this)
	return 0
	return 0
}
func AbeNoLicense__m_isValid_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func AbeNoLicense__m_getLicenseType_0(this int64) int64 {
	return jgetf_UNKNOWN(LicenseTypeFactory__s_getInstance_0())
	return 0
	return 0
}

