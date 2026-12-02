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
// jclass UserEmailEventListenerFactory extends Object
var UserEmailEventListenerFactory__sinit int64 = 0
func UserEmailEventListenerFactory__clinit() int64 {
	if (UserEmailEventListenerFactory__sinit != 0) {
		return 0
	}
	UserEmailEventListenerFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventListenerFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailEventListenerFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventListenerFactory__initFields(this)
	return 0
	return 0
}
func UserEmailEventListenerFactory__new_0() int64 {
	UserEmailEventListenerFactory__clinit()
	var this int64 = jnew(jcid_UserEmailEventListenerFactory, jsize_UserEmailEventListenerFactory)
	_ = this
	UserEmailEventListenerFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventListenerFactory__s_getInstance_3__pOOO(p_abeClientInformation int64, p_userEmailEventConfigurationInterface int64, p_userInterface int64) int64 {
	UserEmailEventListenerFactory__clinit()
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userEmailEventConfigurationInterface int64 = p_userEmailEventConfigurationInterface
	_ = l_userEmailEventConfigurationInterface
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	var l_params int64 = jr_newArray(1)
	_ = l_params
	if (jexc != 0) {
		return 0
	}
	var l_classes int64 = jr_newArray(1)
	_ = l_classes
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_classes, 0, jr_literal(&jls_beeaa677d2fd, "UserInterface"))
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_params, 0, l_userInterface)
	if (jexc != 0) {
		return 0
	}
	return jm_getInstance_4__hOSAA(AbeFactory__s_getInstance_0(), l_abeClientInformation, jm_getEventListenerClassPath_0(l_userEmailEventConfigurationInterface), l_classes, l_params)
	return 0
	return 0
}
var jls_beeaa677d2fd int64 = 0

