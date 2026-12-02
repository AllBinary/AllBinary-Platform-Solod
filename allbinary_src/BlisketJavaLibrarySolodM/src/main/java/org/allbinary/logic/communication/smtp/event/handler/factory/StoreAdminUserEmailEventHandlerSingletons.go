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
// jclass StoreAdminUserEmailEventHandlerSingletons extends Object
// jfield StoreAdminUserEmailEventHandlerSingletons logUtil commonStrings userEmailEventHandlerHashMap
var StoreAdminUserEmailEventHandlerSingletons__sinit int64 = 0
var StoreAdminUserEmailEventHandlerSingletons__sv_instance int64 = 0
func StoreAdminUserEmailEventHandlerSingletons__sget_instance() int64 {
	StoreAdminUserEmailEventHandlerSingletons__clinit()
	return StoreAdminUserEmailEventHandlerSingletons__sv_instance
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__sset_instance(v int64) int64 {
	StoreAdminUserEmailEventHandlerSingletons__clinit()
	StoreAdminUserEmailEventHandlerSingletons__sv_instance = v
	return v
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__clinit() int64 {
	if (StoreAdminUserEmailEventHandlerSingletons__sinit != 0) {
		return 0
	}
	StoreAdminUserEmailEventHandlerSingletons__sinit = 1
	Object__clinit()
	StoreAdminUserEmailEventHandlerSingletons__sv_instance = StoreAdminUserEmailEventHandlerSingletons__new_0()
	return 0
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__initFields(this int64) int64 {
	StoreAdminUserEmailEventHandlerSingletons__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreAdminUserEmailEventHandlerSingletons__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreAdminUserEmailEventHandlerSingletons__uset_userEmailEventHandlerHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__s_getInstance_0() int64 {
	StoreAdminUserEmailEventHandlerSingletons__clinit()
	return StoreAdminUserEmailEventHandlerSingletons__sget_instance()
	return 0
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreAdminUserEmailEventHandlerSingletons__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreAdminUserEmailEventHandlerSingletons__uget_logUtil(this), jgetf_START(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__new_0() int64 {
	StoreAdminUserEmailEventHandlerSingletons__clinit()
	var this int64 = jnew(jcid_StoreAdminUserEmailEventHandlerSingletons, jsize_StoreAdminUserEmailEventHandlerSingletons)
	_ = this
	StoreAdminUserEmailEventHandlerSingletons__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreAdminUserEmailEventHandlerSingletons__m_getInstance_3__pOOO(this int64, p_userEmailEventNameData int64, p_abeClientInformation int64, p_storeFrontInterface int64) int64 {
	var l_userEmailEventNameData int64 = p_userEmailEventNameData
	_ = l_userEmailEventNameData
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreAdminUserEmailEventHandlerSingletons__uget_logUtil(this), jgetf_START(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)), this, jgetf_GET_INSTANCE(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_userEmailEventHandler int64 = jm_get_1__hO(StoreAdminUserEmailEventHandlerSingletons__uget_userEmailEventHandlerHashMap(this), l_userEmailEventNameData)
	_ = l_userEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_userEmailEventHandler == 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreAdminUserEmailEventHandlerSingletons__uget_logUtil(this), jr_literal(&jls_884e754aa974, "Creating New Named UserEmailEventHandler"), this, jgetf_GET_INSTANCE(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
		var l_userVector int64 = jm_getStoreManagers_1__hO(UserEntityFactory__s_getInstance_0(), l_storeFrontInterface)
		_ = l_userVector
		if (jexc != 0) {
			return 0
		}
		var l_newUserEmailEventHandler int64 = jm_getEventHandler_3__hOOO(EmailEventHandlerUtil__s_getInstance_0(), l_abeClientInformation, l_userEmailEventNameData, l_userVector)
		_ = l_newUserEmailEventHandler
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hOO(StoreAdminUserEmailEventHandlerSingletons__uget_userEmailEventHandlerHashMap(this), l_userEmailEventNameData, l_newUserEmailEventHandler)
		if (jexc != 0) {
			return 0
		}
		return l_newUserEmailEventHandler
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreAdminUserEmailEventHandlerSingletons__uget_logUtil(this), jr_literal(&jls_e846a4f678a4, "Returning existing UserEmailEventHandler"), this, jgetf_GET_INSTANCE(StoreAdminUserEmailEventHandlerSingletons__uget_commonStrings(this)))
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

