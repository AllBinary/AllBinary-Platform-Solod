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
// jpackage org.allbinary.logic.communication.smtp.event.handler.factory
// jclass UserEmailEventHandlerSingletons extends Object
// jfield UserEmailEventHandlerSingletons logUtil commonStrings userEmailEventHandlerHashMap
var UserEmailEventHandlerSingletons__sinit int64 = 0
var UserEmailEventHandlerSingletons__sv_instance int64 = 0
func UserEmailEventHandlerSingletons__sget_instance() int64 {
	UserEmailEventHandlerSingletons__clinit()
	return UserEmailEventHandlerSingletons__sv_instance
	return 0
}
func UserEmailEventHandlerSingletons__sset_instance(v int64) int64 {
	UserEmailEventHandlerSingletons__clinit()
	UserEmailEventHandlerSingletons__sv_instance = v
	return v
	return 0
}
func UserEmailEventHandlerSingletons__clinit() int64 {
	if (UserEmailEventHandlerSingletons__sinit != 0) {
		return 0
	}
	UserEmailEventHandlerSingletons__sinit = 1
	Object__clinit()
	UserEmailEventHandlerSingletons__sv_instance = UserEmailEventHandlerSingletons__new_0()
	return 0
	return 0
}
func UserEmailEventHandlerSingletons__initFields(this int64) int64 {
	UserEmailEventHandlerSingletons__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEmailEventHandlerSingletons__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEmailEventHandlerSingletons__uset_userEmailEventHandlerHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventHandlerSingletons__s_getInstance_0() int64 {
	UserEmailEventHandlerSingletons__clinit()
	return UserEmailEventHandlerSingletons__sget_instance()
	return 0
	return 0
}
func UserEmailEventHandlerSingletons__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventHandlerSingletons__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventHandlerSingletons__uget_logUtil(this), jgetf_START(UserEmailEventHandlerSingletons__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(UserEmailEventHandlerSingletons__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func UserEmailEventHandlerSingletons__new_0() int64 {
	UserEmailEventHandlerSingletons__clinit()
	var this int64 = jnew(jcid_UserEmailEventHandlerSingletons, jsize_UserEmailEventHandlerSingletons)
	_ = this
	UserEmailEventHandlerSingletons__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventHandlerSingletons__m_getInstance_3__pOOO(this int64, p_abeClientInformation int64, p_userEmailEventNameData int64, p_userInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_userInterface int64 = p_userInterface
	_ = l_userInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventHandlerSingletons__uget_logUtil(this), jgetf_START(UserEmailEventHandlerSingletons__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(UserEmailEventHandlerSingletons__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_userEmailEventHandler int64 = jm_get_1__hO(UserEmailEventHandlerSingletons__uget_userEmailEventHandlerHashMap(this), l_userEmailEventNameData)
	_ = l_userEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_userEmailEventHandler == 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserEmailEventHandlerSingletons__uget_logUtil(this), jr_literal(&jls_884e754aa974, "Creating New Named UserEmailEventHandler"), this, jgetf_GET_INSTANCE(UserEmailEventHandlerSingletons__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
		var l_newUserEmailEventHandler int64 = UserEmailEventHandler__new_0()
		_ = l_newUserEmailEventHandler
		if (jexc != 0) {
			return 0
		}
		var l_vector int64 = EmailEventHandlerUtil__s_getUserEmailEventListenerVector_3__hOOO(l_abeClientInformation, l_userEmailEventNameData, l_userInterface)
		_ = l_vector
		if (jexc != 0) {
			return 0
		}
		jm_addListener_1__hO(l_newUserEmailEventHandler, l_vector)
		if (jexc != 0) {
			return 0
		}
		jm_addListener_1__hO(l_newUserEmailEventHandler, LogUserEmailEventListenerModule__new_0())
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hOO(UserEmailEventHandlerSingletons__uget_userEmailEventHandlerHashMap(this), l_userEmailEventNameData, l_newUserEmailEventHandler)
		if (jexc != 0) {
			return 0
		}
		return l_newUserEmailEventHandler
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserEmailEventHandlerSingletons__uget_logUtil(this), jr_literal(&jls_e846a4f678a4, "Returning existing UserEmailEventHandler"), this, jgetf_GET_INSTANCE(UserEmailEventHandlerSingletons__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
		return l_userEmailEventHandler
	}
	return 0
	return 0
}
var jls_884e754aa974 int64 = 0
var jls_e846a4f678a4 int64 = 0

