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
// jclass BasicEmailInfo extends Object
// jfield BasicEmailInfo logUtil subject textBody emailServerConfigurationInterface
var BasicEmailInfo__sinit int64 = 0
func BasicEmailInfo__clinit() int64 {
	if (BasicEmailInfo__sinit != 0) {
		return 0
	}
	BasicEmailInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicEmailInfo__initFields(this int64) int64 {
	BasicEmailInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicEmailInfo__init_2(this int64, p_subject int64, p_textBody int64) int64 {
	var l_subject int64 = p_subject
	_ = l_subject
	var l_textBody int64 = p_textBody
	_ = l_textBody
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicEmailInfo__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(BasicEmailInfo__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	}
	BasicEmailInfo__uset_subject(this, l_subject)
	BasicEmailInfo__uset_textBody(this, l_textBody)
	return 0
	return 0
}
func BasicEmailInfo__new_2(p_subject int64, p_textBody int64) int64 {
	BasicEmailInfo__clinit()
	var this int64 = jnew(jcid_BasicEmailInfo, jsize_BasicEmailInfo)
	_ = this
	BasicEmailInfo__init_2(this, p_subject, p_textBody)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicEmailInfo__m_getSubject_0(this int64) int64 {
	return BasicEmailInfo__uget_subject(this)
	return 0
	return 0
}
func BasicEmailInfo__m_getTextBody_0(this int64) int64 {
	return BasicEmailInfo__uget_textBody(this)
	return 0
	return 0
}
func BasicEmailInfo__m_getEmailServerConfigurationInterface_0(this int64) int64 {
	return BasicEmailInfo__uget_emailServerConfigurationInterface(this)
	return 0
	return 0
}
func BasicEmailInfo__m_setEmailServerConfigurationInterface_1__pO(this int64, p_emailServerConfigurationInterface int64) int64 {
	var l_emailServerConfigurationInterface int64 = p_emailServerConfigurationInterface
	_ = l_emailServerConfigurationInterface
	BasicEmailInfo__uset_emailServerConfigurationInterface(this, l_emailServerConfigurationInterface)
	return 0
	return 0
}
func BasicEmailInfo__m_toString_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getEmailServerConfigurationInterface_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7c413b812ec9, "Subject: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getSubject_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_caad6c8f5e6b, "\x0aText Body: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getTextBody_0(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func BasicEmailInfo__m_init_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_7c413b812ec9 int64 = 0
var jls_caad6c8f5e6b int64 = 0

