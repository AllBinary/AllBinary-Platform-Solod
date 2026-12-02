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
// jpackage org.allbinary.logic.communication.smtp.configuration.user.event
// jclass UserEmailEventsConfiguration extends Object implements UserEmailEventsConfigurationInterface
// jfield UserEmailEventsConfiguration logUtil commonStrings emailEventHashMap
var UserEmailEventsConfiguration__sinit int64 = 0
func UserEmailEventsConfiguration__clinit() int64 {
	if (UserEmailEventsConfiguration__sinit != 0) {
		return 0
	}
	UserEmailEventsConfiguration__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventsConfiguration__initFields(this int64) int64 {
	UserEmailEventsConfiguration__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfiguration__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventsConfiguration__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfiguration__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventsConfiguration__new_0() int64 {
	UserEmailEventsConfiguration__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfiguration, jsize_UserEmailEventsConfiguration)
	_ = this
	UserEmailEventsConfiguration__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventsConfiguration__init_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfiguration__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventsConfiguration__new_1(p_hashMap int64) int64 {
	UserEmailEventsConfiguration__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfiguration, jsize_UserEmailEventsConfiguration)
	_ = this
	UserEmailEventsConfiguration__init_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventsConfiguration__m_init_0(this int64) int64 {
	UserEmailEventsConfiguration__uset_emailEventHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventsConfiguration__uget_logUtil(this), jgetf_CONSTRUCTOR(UserEmailEventsConfiguration__uget_commonStrings(this)), this, jr_literal(&jls_e347040ebc30, " Constructor"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func UserEmailEventsConfiguration__m_getEventConfigurationHashMap_0(this int64) int64 {
	return UserEmailEventsConfiguration__uget_emailEventHashMap(this)
	return 0
	return 0
}
func UserEmailEventsConfiguration__m_addUserEmailEventConfiguration_1__pO(this int64, p_userEmailEventConfigurationInterface int64) int64 {
	var l_userEmailEventConfigurationInterface int64 = p_userEmailEventConfigurationInterface
	_ = l_userEmailEventConfigurationInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventsConfiguration__uget_logUtil(this), jr_concat(jr_literal(&jls_d5b2fbc139ce, "Adding: "), jm_log_0(l_userEmailEventConfigurationInterface)), this, jr_literal(&jls_12910a0b5041, "addUserEmailEventConfiguration"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_put_2__hSO(UserEmailEventsConfiguration__uget_emailEventHashMap(this), jm_getName_0(l_userEmailEventConfigurationInterface), l_userEmailEventConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventsConfiguration__m_getEventListener_3__pOOO(this int64, p_abeClientInformation int64, p_userEmailEventNameData int64, p_userInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	var l_userEmailEventConfigurationInterface int64 = jm_get_1__hS(UserEmailEventsConfiguration__uget_emailEventHashMap(this), jm_toString_0(l_userEmailEventNameData))
	_ = l_userEmailEventConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	return UserEmailEventListenerFactory__s_getInstance_3__hOOO(l_abeClientInformation, l_userEmailEventConfigurationInterface, l_userInterface)
	return 0
	return 0
}
var jls_e347040ebc30 int64 = 0
var jls_d5b2fbc139ce int64 = 0
var jls_12910a0b5041 int64 = 0

