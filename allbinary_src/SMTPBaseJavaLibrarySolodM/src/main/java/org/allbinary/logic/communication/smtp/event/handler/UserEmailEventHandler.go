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
// jpackage org.allbinary.logic.communication.smtp.event.handler
// jclass UserEmailEventHandler extends Object
// jfield UserEmailEventHandler emailVector emailInfo userEmailEventNameData
var UserEmailEventHandler__sinit int64 = 0
func UserEmailEventHandler__clinit() int64 {
	if (UserEmailEventHandler__sinit != 0) {
		return 0
	}
	UserEmailEventHandler__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventHandler__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailEventHandler__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventHandler__initFields(this)
	UserEmailEventHandler__uset_emailVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandler__new_0() int64 {
	UserEmailEventHandler__clinit()
	var this int64 = jnew(jcid_UserEmailEventHandler, jsize_UserEmailEventHandler)
	_ = this
	UserEmailEventHandler__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventHandler__m_receiveEmailInfo_2__pOO(this int64, p_userEmailEventNameData int64, p_emailInfo int64) int64 {
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_emailInfo int64 = p_emailInfo
	_ = l_emailInfo
	UserEmailEventHandler__uset_userEmailEventNameData(this, l_userEmailEventNameData)
	UserEmailEventHandler__uset_emailInfo(this, l_emailInfo)
	jm_fireEmailEvent_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandler__m_addListener_1__pO(this int64, p_vector int64) int64 {
	var l_vector int64 = p_vector
	_ = l_vector
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68325 bool = true
		_ = jfirst_N68325
		for {
			if (!jfirst_N68325) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68325 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userEmailEventListenerInterface int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_userEmailEventListenerInterface
			if (jexc != 0) {
				break
			}
			jm_addListener_1__hO(this, l_userEmailEventListenerInterface)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandler__m_addListener_1__pO(this int64, p_emailEventListenerInterface int64) int64 {
	var l_emailEventListenerInterface int64 = p_emailEventListenerInterface
	_ = l_emailEventListenerInterface
	jm_add_1__hO(UserEmailEventHandler__uget_emailVector(this), l_emailEventListenerInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandler__m_removeListener_1__pO(this int64, p_emailEventListenerInterface int64) int64 {
	var l_emailEventListenerInterface int64 = p_emailEventListenerInterface
	_ = l_emailEventListenerInterface
	jm_remove_1__hO(UserEmailEventHandler__uget_emailVector(this), l_emailEventListenerInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandler__m_fireEmailEvent_0(this int64) int64 {
	var l_emailEvent int64 = EmailEvent__new_4(this, UserEmailEventHandler__uget_userEmailEventNameData(this), UserEmailEventHandler__uget_emailInfo(this), 0)
	_ = l_emailEvent
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(UserEmailEventHandler__uget_emailVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68826 bool = true
		_ = jfirst_N68826
		for {
			if (!jfirst_N68826) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68826 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_emailEventListenerInterface int64 = jm_get_1__hI(UserEmailEventHandler__uget_emailVector(this), l_index)
			_ = l_emailEventListenerInterface
			if (jexc != 0) {
				break
			}
			jm_onEmailSendRequest_1__hO(l_emailEventListenerInterface, l_emailEvent)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

