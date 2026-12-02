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
// jpackage org.allbinary.logic.communication.smtp.info
// jclass StoreEmailInfo extends BasicEmailInfo
// jfield StoreEmailInfo logUtil storeFrontInterface
var StoreEmailInfo__sinit int64 = 0
func StoreEmailInfo__clinit() int64 {
	if (StoreEmailInfo__sinit != 0) {
		return 0
	}
	StoreEmailInfo__sinit = 1
	BasicEmailInfo__clinit()
	return 0
	return 0
}
func StoreEmailInfo__initFields(this int64) int64 {
	StoreEmailInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreEmailInfo__init_3(this int64, p_storeFrontInterface int64, p_subject int64, p_textBody int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	var l_subject int64 = p_subject
	_ = l_subject
	var l_textBody int64 = p_textBody
	_ = l_textBody
	BasicEmailInfo__init_2(this, l_subject, l_textBody)
	if (jexc != 0) {
		return 0
	}
	StoreEmailInfo__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(StoreEmailInfo__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	StoreEmailInfo__uset_storeFrontInterface(this, l_storeFrontInterface)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreEmailInfo__new_3(p_storeFrontInterface int64, p_subject int64, p_textBody int64) int64 {
	StoreEmailInfo__clinit()
	var this int64 = jnew(jcid_StoreEmailInfo, jsize_StoreEmailInfo)
	_ = this
	StoreEmailInfo__init_3(this, p_storeFrontInterface, p_subject, p_textBody)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreEmailInfo__m_init_0(this int64) int64 {
	var l_contextConfigurationInterface int64 = jm_getContextConfigurationInterface_0(StoreEmailInfo__uget_storeFrontInterface(this))
	_ = l_contextConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_emailServerConfigurationInterface int64 = jm_getEmailServerConfigurationInterface_0(l_contextConfigurationInterface)
	_ = l_emailServerConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	jm_setEmailServerConfigurationInterface_1__hO(this, l_emailServerConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

