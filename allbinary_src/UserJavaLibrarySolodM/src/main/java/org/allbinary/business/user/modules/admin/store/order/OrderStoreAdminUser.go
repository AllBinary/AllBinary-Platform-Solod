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
// jpackage org.allbinary.business.user.modules.admin.store.order
// jclass OrderStoreAdminUser extends User
var OrderStoreAdminUser__sinit int64 = 0
func OrderStoreAdminUser__clinit() int64 {
	if (OrderStoreAdminUser__sinit != 0) {
		return 0
	}
	OrderStoreAdminUser__sinit = 1
	User__clinit()
	return 0
	return 0
}
func OrderStoreAdminUser__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderStoreAdminUser__init_0(this int64) int64 {
	User__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderStoreAdminUser__initFields(this)
	return 0
	return 0
}
func OrderStoreAdminUser__new_0() int64 {
	OrderStoreAdminUser__clinit()
	var this int64 = jnew(jcid_OrderStoreAdminUser, jsize_OrderStoreAdminUser)
	_ = this
	OrderStoreAdminUser__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderStoreAdminUser__init_1(this int64, p_userHashMap int64) int64 {
	var l_userHashMap int64 = p_userHashMap
	_ = l_userHashMap
	User__init_1(this, l_userHashMap)
	if (jexc != 0) {
		return 0
	}
	OrderStoreAdminUser__initFields(this)
	return 0
	return 0
}
func OrderStoreAdminUser__new_1(p_userHashMap int64) int64 {
	OrderStoreAdminUser__clinit()
	var this int64 = jnew(jcid_OrderStoreAdminUser, jsize_OrderStoreAdminUser)
	_ = this
	OrderStoreAdminUser__init_1(this, p_userHashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderStoreAdminUser__m_validateSession_1__pO(this int64, p_weblisketSession int64) int64 {
	var l_weblisketSession int64 = p_weblisketSession
	_ = l_weblisketSession
	User__m_validateSession_1__hO(this, l_weblisketSession)
	if (jexc != 0) {
		return 0
	}
	jm_updateSession_1__hO(this, l_weblisketSession)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderStoreAdminUser__m_updateSession_1__pO(this int64, p_weblisketSession int64) int64 {
	var l_weblisketSession int64 = p_weblisketSession
	_ = l_weblisketSession
	jm_setStoreName_1__hU(l_weblisketSession, jm_getPermissions_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

