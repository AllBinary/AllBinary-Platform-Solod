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
// jclass UserEmailEventsConfigurationMapping extends Object implements TableMappingInterface
// jfield UserEmailEventsConfigurationMapping userEmailEventsConfigurationInterface
var UserEmailEventsConfigurationMapping__sinit int64 = 0
func UserEmailEventsConfigurationMapping__clinit() int64 {
	if (UserEmailEventsConfigurationMapping__sinit != 0) {
		return 0
	}
	UserEmailEventsConfigurationMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventsConfigurationMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailEventsConfigurationMapping__init_1(this int64, p_userEmailEventsConfigurationInterface int64) int64 {
	var l_userEmailEventsConfigurationInterface int64 = p_userEmailEventsConfigurationInterface
	_ = l_userEmailEventsConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfigurationMapping__initFields(this)
	UserEmailEventsConfigurationMapping__uset_userEmailEventsConfigurationInterface(this, l_userEmailEventsConfigurationInterface)
	return 0
	return 0
}
func UserEmailEventsConfigurationMapping__new_1(p_userEmailEventsConfigurationInterface int64) int64 {
	UserEmailEventsConfigurationMapping__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfigurationMapping, jsize_UserEmailEventsConfigurationMapping)
	_ = this
	UserEmailEventsConfigurationMapping__init_1(this, p_userEmailEventsConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventsConfigurationMapping__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func UserEmailEventsConfigurationMapping__m_getKey_0(this int64) int64 {
	return UserEmailEventsConfigurationData__sget_NAME()
	return 0
	return 0
}
func UserEmailEventsConfigurationMapping__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}

