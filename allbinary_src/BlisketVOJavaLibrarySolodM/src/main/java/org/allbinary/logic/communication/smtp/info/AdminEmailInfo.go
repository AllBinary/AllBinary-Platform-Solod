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
// jclass AdminEmailInfo extends BasicEmailInfo
// jfield AdminEmailInfo logUtil
var AdminEmailInfo__sinit int64 = 0
func AdminEmailInfo__clinit() int64 {
	if (AdminEmailInfo__sinit != 0) {
		return 0
	}
	AdminEmailInfo__sinit = 1
	BasicEmailInfo__clinit()
	return 0
	return 0
}
func AdminEmailInfo__initFields(this int64) int64 {
	AdminEmailInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminEmailInfo__init_2(this int64, p_subject int64, p_textBody int64) int64 {
	var l_subject int64 = p_subject
	_ = l_subject
	var l_textBody int64 = p_textBody
	_ = l_textBody
	BasicEmailInfo__init_2(this, l_subject, l_textBody)
	if (jexc != 0) {
		return 0
	}
	AdminEmailInfo__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(AdminEmailInfo__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminEmailInfo__new_2(p_subject int64, p_textBody int64) int64 {
	AdminEmailInfo__clinit()
	var this int64 = jnew(jcid_AdminEmailInfo, jsize_AdminEmailInfo)
	_ = this
	AdminEmailInfo__init_2(this, p_subject, p_textBody)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdminEmailInfo__m_init_0(this int64) int64 {
	var l_adminConfigurationInterface int64 = AdminConfiguration__new_0()
	_ = l_adminConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_contextConfigurationInterface int64 = jm_getContextConfigurationInterface_0(l_adminConfigurationInterface)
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

