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
// jpackage org.allbinary.logic.communication.smtp.event.modules.log
// jclass LogUserEmailEventListenerModule extends Object implements UserEmailEventListenerInterface
// jfield LogUserEmailEventListenerModule logUtil
var LogUserEmailEventListenerModule__sinit int64 = 0
func LogUserEmailEventListenerModule__clinit() int64 {
	if (LogUserEmailEventListenerModule__sinit != 0) {
		return 0
	}
	LogUserEmailEventListenerModule__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LogUserEmailEventListenerModule__initFields(this int64) int64 {
	LogUserEmailEventListenerModule__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogUserEmailEventListenerModule__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogUserEmailEventListenerModule__initFields(this)
	return 0
	return 0
}
func LogUserEmailEventListenerModule__new_0() int64 {
	LogUserEmailEventListenerModule__clinit()
	var this int64 = jnew(jcid_LogUserEmailEventListenerModule, jsize_LogUserEmailEventListenerModule)
	_ = this
	LogUserEmailEventListenerModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogUserEmailEventListenerModule__m_onEmailSendRequest_1__pO(this int64, p_userEmailInfoEvent int64) int64 {
	var l_userEmailInfoEvent int64 = p_userEmailInfoEvent
	_ = l_userEmailInfoEvent
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_message int64 = jr_concat(jr_literal(&jls_e653088d2021, "Logging EmailEvent - Temporary Listener for debugging.\x0a\x0a"), jm_toString_0(l_userEmailInfoEvent))
		_ = l_message
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(LogUserEmailEventListenerModule__uget_logUtil(this), l_message, this, jr_literal(&jls_af35217cd4cc, "onEmailSendRequest"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_e653088d2021 int64 = 0
var jls_af35217cd4cc int64 = 0

