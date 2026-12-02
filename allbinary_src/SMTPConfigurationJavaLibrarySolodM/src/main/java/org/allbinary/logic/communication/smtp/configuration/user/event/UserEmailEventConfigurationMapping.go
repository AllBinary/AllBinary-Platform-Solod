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
// jclass UserEmailEventConfigurationMapping extends Object implements TableMappingInterface
// jfield UserEmailEventConfigurationMapping userEmailEventConfigurationInterface
var UserEmailEventConfigurationMapping__sinit int64 = 0
func UserEmailEventConfigurationMapping__clinit() int64 {
	if (UserEmailEventConfigurationMapping__sinit != 0) {
		return 0
	}
	UserEmailEventConfigurationMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventConfigurationMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailEventConfigurationMapping__init_1(this int64, p_userEmailEventConfigurationInterface int64) int64 {
	var l_userEmailEventConfigurationInterface int64 = p_userEmailEventConfigurationInterface
	_ = l_userEmailEventConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventConfigurationMapping__initFields(this)
	UserEmailEventConfigurationMapping__uset_userEmailEventConfigurationInterface(this, l_userEmailEventConfigurationInterface)
	return 0
	return 0
}
func UserEmailEventConfigurationMapping__new_1(p_userEmailEventConfigurationInterface int64) int64 {
	UserEmailEventConfigurationMapping__clinit()
	var this int64 = jnew(jcid_UserEmailEventConfigurationMapping, jsize_UserEmailEventConfigurationMapping)
	_ = this
	UserEmailEventConfigurationMapping__init_1(this, p_userEmailEventConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventConfigurationMapping__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, UserEmailEventConfigurationData__sget_NAME(), jm_getName_0(UserEmailEventConfigurationMapping__uget_userEmailEventConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, UserEmailEventConfigurationData__sget_LISTENER_CLASSPATH(), jm_getEventListenerClassPath_0(UserEmailEventConfigurationMapping__uget_userEmailEventConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func UserEmailEventConfigurationMapping__m_getKey_0(this int64) int64 {
	return UserEmailEventConfigurationData__sget_NAME()
	return 0
	return 0
}
func UserEmailEventConfigurationMapping__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getName_0(UserEmailEventConfigurationMapping__uget_userEmailEventConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getEventListenerClassPath_0(UserEmailEventConfigurationMapping__uget_userEmailEventConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}

