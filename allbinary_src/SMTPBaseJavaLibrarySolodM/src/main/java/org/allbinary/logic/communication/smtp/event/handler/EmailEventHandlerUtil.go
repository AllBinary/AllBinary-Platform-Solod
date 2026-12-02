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
// jclass EmailEventHandlerUtil extends Object
// jfield EmailEventHandlerUtil logUtil
var EmailEventHandlerUtil__sinit int64 = 0
var EmailEventHandlerUtil__sv_instance int64 = 0
func EmailEventHandlerUtil__sget_instance() int64 {
	EmailEventHandlerUtil__clinit()
	return EmailEventHandlerUtil__sv_instance
	return 0
}
func EmailEventHandlerUtil__sset_instance(v int64) int64 {
	EmailEventHandlerUtil__clinit()
	EmailEventHandlerUtil__sv_instance = v
	return v
	return 0
}
func EmailEventHandlerUtil__clinit() int64 {
	if (EmailEventHandlerUtil__sinit != 0) {
		return 0
	}
	EmailEventHandlerUtil__sinit = 1
	Object__clinit()
	EmailEventHandlerUtil__sv_instance = EmailEventHandlerUtil__new_0()
	return 0
	return 0
}
func EmailEventHandlerUtil__initFields(this int64) int64 {
	EmailEventHandlerUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func EmailEventHandlerUtil__s_getInstance_0() int64 {
	EmailEventHandlerUtil__clinit()
	return EmailEventHandlerUtil__sget_instance()
	return 0
	return 0
}
func EmailEventHandlerUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailEventHandlerUtil__initFields(this)
	return 0
	return 0
}
func EmailEventHandlerUtil__new_0() int64 {
	EmailEventHandlerUtil__clinit()
	var this int64 = jnew(jcid_EmailEventHandlerUtil, jsize_EmailEventHandlerUtil)
	_ = this
	EmailEventHandlerUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func EmailEventHandlerUtil__m_getEventHandler_3__pOOO(this int64, p_abeClientInformation int64, p_userEmailEventNameData int64, p_userVector int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_userVector int64 = p_userVector
	_ = l_userVector
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9b02f9cc6162, "Returning UserEmailEventHandler for "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_userVector))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c8c0ce4671a0, " users."))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(EmailEventHandlerUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_d21599ca7a2b, "getEventHandler"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_userEmailEventHandler int64 = UserEmailEventHandler__new_0()
	_ = l_userEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	jm_addListener_1__hO(l_userEmailEventHandler, LogUserEmailEventListenerModule__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_userVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71244 bool = true
		_ = jfirst_N71244
		for {
			if (!jfirst_N71244) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71244 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userInterface int64 = jm_get_1__hI(l_userVector, l_index)
			_ = l_userInterface
			if (jexc != 0) {
				break
			}
			var l_vector int64 = EmailEventHandlerUtil__s_getUserEmailEventListenerVector_3__hOOO(l_abeClientInformation, l_userEmailEventNameData, l_userInterface)
			_ = l_vector
			if (jexc != 0) {
				break
			}
			jm_addListener_1__hO(l_userEmailEventHandler, l_vector)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_userEmailEventHandler
	return 0
	return 0
}
func EmailEventHandlerUtil__s_getUserEmailEventListenerVector_3__pOOO(p_abeClientInformation int64, p_userEmailEventNameData int64, p_userInterface int64) int64 {
	EmailEventHandlerUtil__clinit()
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	var l_userConfigurationInterface int64 = jm_getUserConfigurationInterface_0(l_userInterface)
	_ = l_userConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_userEmailConfigurationInterface int64 = jm_getUserEmailConfigurationInterface_0(l_userConfigurationInterface)
	_ = l_userEmailConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventsConfigurationInterface int64 = jm_getUserEmailEventsConfigurationInterface_0(l_userEmailConfigurationInterface)
	_ = l_userEmailEventsConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventListenerInterface int64 = jm_getEventListener_3__hOOO(l_userEmailEventsConfigurationInterface, l_abeClientInformation, l_userEmailEventNameData, l_userInterface)
	_ = l_userEmailEventListenerInterface
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, l_userEmailEventListenerInterface)
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
var jls_9b02f9cc6162 int64 = 0
var jls_c8c0ce4671a0 int64 = 0
var jls_d21599ca7a2b int64 = 0

