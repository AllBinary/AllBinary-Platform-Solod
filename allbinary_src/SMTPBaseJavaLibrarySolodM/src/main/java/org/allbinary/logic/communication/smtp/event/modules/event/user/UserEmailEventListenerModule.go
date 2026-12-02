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
// jpackage org.allbinary.logic.communication.smtp.event.modules.event.user
// jclass UserEmailEventListenerModule extends Object implements UserEmailEventListenerInterface
// jfield UserEmailEventListenerModule logUtil userInterface
var UserEmailEventListenerModule__sinit int64 = 0
func UserEmailEventListenerModule__clinit() int64 {
	if (UserEmailEventListenerModule__sinit != 0) {
		return 0
	}
	UserEmailEventListenerModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventListenerModule__initFields(this int64) int64 {
	UserEmailEventListenerModule__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventListenerModule__init_1(this int64, p_userInterface int64) int64 {
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventListenerModule__initFields(this)
	UserEmailEventListenerModule__uset_userInterface(this, l_userInterface)
	return 0
	return 0
}
func UserEmailEventListenerModule__new_1(p_userInterface int64) int64 {
	UserEmailEventListenerModule__clinit()
	var this int64 = jnew(jcid_UserEmailEventListenerModule, jsize_UserEmailEventListenerModule)
	_ = this
	UserEmailEventListenerModule__init_1(this, p_userInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventListenerModule__m_onEmailSendFailure_1__pO(this int64, p_emailEvent int64) int64 {
	var l_emailEvent int64 = p_emailEvent
	_ = l_emailEvent
	var l_to int64 = jm_getSecondaryEmail_0(UserEmailEventListenerModule__uget_userInterface(this))
	_ = l_to
	if (jexc != 0) {
		return 0
	}
	var l_email int64 = BasicEmail__new_2(jm_getEmailInfo_0(l_emailEvent), l_to)
	_ = l_email
	if (jexc != 0) {
		return 0
	}
	jm_offer_1__hO(EmailQueueFactory__s_getInstance_0(), jm_getEmail_0(l_email))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventListenerModule__m_onEmailSendRequest_1__pO(this int64, p_emailEvent int64) int64 {
	var l_emailEvent int64 = p_emailEvent
	_ = l_emailEvent
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventListenerModule__uget_logUtil(this), jr_concat(jr_literal(&jls_16fcb1666c23, "Add Email To Que For Sending: "), jm_toString_0(l_emailEvent)), this, jr_literal(&jls_af35217cd4cc, "onEmailSendRequest"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_to int64 = jm_getMainEmail_0(UserEmailEventListenerModule__uget_userInterface(this))
	_ = l_to
	if (jexc != 0) {
		return 0
	}
	var l_email int64 = BasicEmail__new_2(jm_getEmailInfo_0(l_emailEvent), l_to)
	_ = l_email
	if (jexc != 0) {
		return 0
	}
	jm_offer_1__hO(EmailQueueFactory__s_getInstance_0(), jm_getEmail_0(l_email))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_16fcb1666c23 int64 = 0
var jls_af35217cd4cc int64 = 0

