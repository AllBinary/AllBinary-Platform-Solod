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
// jpackage org.allbinary.logic.system.os.android
// jclass AndroidOS extends GenericOperatingSystem
// jfield AndroidOS stringBuffer DEVICE_ID DEVICE_SOFTWARE_VERSION LINE_1_NUMBER OUYA
var AndroidOS__sinit int64 = 0
func AndroidOS__clinit() int64 {
	if (AndroidOS__sinit != 0) {
		return 0
	}
	AndroidOS__sinit = 1
	GenericOperatingSystem__clinit()
	return 0
	return 0
}
func AndroidOS__initFields(this int64) int64 {
	AndroidOS__uset_stringBuffer(this, StringMaker__new_0())
	if (jexc != 0) {
		return 0
	}
	AndroidOS__uset_DEVICE_ID(this, jr_literal(&jls_1623de9085ef, "DeviceId"))
	if (jexc != 0) {
		return 0
	}
	AndroidOS__uset_DEVICE_SOFTWARE_VERSION(this, jr_literal(&jls_f64660bda5e6, "DeviceSoftwareVersion"))
	if (jexc != 0) {
		return 0
	}
	AndroidOS__uset_LINE_1_NUMBER(this, jr_literal(&jls_e81c2199ce74, "Line1Number"))
	if (jexc != 0) {
		return 0
	}
	AndroidOS__uset_OUYA(this, jr_literal(&jls_d5ca130b3c49, "ouya"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidOS__init_0(this int64) int64 {
	GenericOperatingSystem__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AndroidOS__initFields(this)
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_SDK_VERSION > 10))) {
		AndroidOS__uset_scalable(this, 1)
	}
	var l_properties int64 = AndroidSystemProperties__s_getInstance_0()
	_ = l_properties
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonSeps__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), AndroidOS__uget_DEVICE_ID(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getDeviceId_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), AndroidOS__uget_DEVICE_SOFTWARE_VERSION(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getDeviceSoftwareVersion_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), AndroidOS__uget_LINE_1_NUMBER(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getLine1Number_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_931dab1fab7f, "NetworkCountryIso"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getNetworkCountryIso_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_46b5ff3a5259, "NetworkOperator"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getNetworkOperator_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_c4776b7842ec, "NetworkOperatorName"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getNetworkOperatorName_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_5aece960ca19, "NetworkType"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(AndroidOS__uget_stringBuffer(this), jm_getNetworkType_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_94f8337988ba, "PhoneType"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_appendint_1__hI(AndroidOS__uget_stringBuffer(this), jm_getPhoneType_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_edc123b8dadd, "SimCountryIso"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getSimCountryIso_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_a4fe6af14404, "SimOperator"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getSimOperator_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_1b0f0e8656ed, "SimOperatorName"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getSimOperatorName_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_87aa890ad284, "SimSerialNumber"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getSimSerialNumber_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_2f4ab75640d9, "SubscriberId"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getSubscriberId_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_28e0169b3a4e, "VoiceMailAlphaTag"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getVoiceMailAlphaTag_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jr_literal(&jls_b73e1120cce3, "VoiceMailNumber"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_EQUALS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jm_getVoiceMailNumber_0(l_properties))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(AndroidOS__uget_stringBuffer(this), jgetf_SPACE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidOS__new_0() int64 {
	AndroidOS__clinit()
	var this int64 = jnew(jcid_AndroidOS, jsize_AndroidOS)
	_ = this
	AndroidOS__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidOS__m_isOverScan_0(this int64) int64 {
	var l_properties int64 = AndroidSystemProperties__s_getInstance_0()
	_ = l_properties
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_indexOf_1__hS(jm_toLowerCase_0(jm_getDevice_0(l_properties)), AndroidOS__uget_OUYA(this)) >= 0))) {
		return 1
	}
	return 0
	return 0
	return 0
}
func AndroidOS__m_getOverScanXPercent_0(this int64) int64 {
	return 90
	return 0
	return 0
}
func AndroidOS__m_getOverScanYPercent_0(this int64) int64 {
	return 90
	return 0
	return 0
}
func AndroidOS__m_toString_0(this int64) int64 {
	var l_osBuffer int64 = StringMaker__new_0()
	_ = l_osBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_osBuffer, GenericOperatingSystem__m_toString_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_osBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_osBuffer, jr_literal(&jls_fe18802f3ddf, "Other System Info: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_osBuffer, jm_toString_0(AndroidOS__uget_stringBuffer(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_osBuffer)
	return 0
	return 0
}
var jls_1623de9085ef int64 = 0
var jls_f64660bda5e6 int64 = 0
var jls_e81c2199ce74 int64 = 0
var jls_d5ca130b3c49 int64 = 0
var jls_931dab1fab7f int64 = 0
var jls_46b5ff3a5259 int64 = 0
var jls_c4776b7842ec int64 = 0
var jls_5aece960ca19 int64 = 0
var jls_94f8337988ba int64 = 0
var jls_edc123b8dadd int64 = 0
var jls_a4fe6af14404 int64 = 0
var jls_1b0f0e8656ed int64 = 0
var jls_87aa890ad284 int64 = 0
var jls_2f4ab75640d9 int64 = 0
var jls_28e0169b3a4e int64 = 0
var jls_b73e1120cce3 int64 = 0
var jls_fe18802f3ddf int64 = 0

