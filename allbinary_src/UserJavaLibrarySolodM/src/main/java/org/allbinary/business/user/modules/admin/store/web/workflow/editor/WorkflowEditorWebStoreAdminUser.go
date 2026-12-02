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
// jpackage org.allbinary.business.user.modules.admin.store.web.workflow.editor
// jclass WorkflowEditorWebStoreAdminUser extends User
var WorkflowEditorWebStoreAdminUser__sinit int64 = 0
func WorkflowEditorWebStoreAdminUser__clinit() int64 {
	if (WorkflowEditorWebStoreAdminUser__sinit != 0) {
		return 0
	}
	WorkflowEditorWebStoreAdminUser__sinit = 1
	User__clinit()
	return 0
	return 0
}
func WorkflowEditorWebStoreAdminUser__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkflowEditorWebStoreAdminUser__init_0(this int64) int64 {
	User__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkflowEditorWebStoreAdminUser__initFields(this)
	return 0
	return 0
}
func WorkflowEditorWebStoreAdminUser__new_0() int64 {
	WorkflowEditorWebStoreAdminUser__clinit()
	var this int64 = jnew(jcid_WorkflowEditorWebStoreAdminUser, jsize_WorkflowEditorWebStoreAdminUser)
	_ = this
	WorkflowEditorWebStoreAdminUser__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkflowEditorWebStoreAdminUser__init_1(this int64, p_userHashMap int64) int64 {
	var l_userHashMap int64 = p_userHashMap
	_ = l_userHashMap
	User__init_1(this, l_userHashMap)
	if (jexc != 0) {
		return 0
	}
	WorkflowEditorWebStoreAdminUser__initFields(this)
	return 0
	return 0
}
func WorkflowEditorWebStoreAdminUser__new_1(p_userHashMap int64) int64 {
	WorkflowEditorWebStoreAdminUser__clinit()
	var this int64 = jnew(jcid_WorkflowEditorWebStoreAdminUser, jsize_WorkflowEditorWebStoreAdminUser)
	_ = this
	WorkflowEditorWebStoreAdminUser__init_1(this, p_userHashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkflowEditorWebStoreAdminUser__m_validateSession_1__pO(this int64, p_weblisketSession int64) int64 {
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
func WorkflowEditorWebStoreAdminUser__m_updateSession_1__pO(this int64, p_weblisketSession int64) int64 {
	var l_weblisketSession int64 = p_weblisketSession
	_ = l_weblisketSession
	jm_setStoreName_1__hU(l_weblisketSession, jm_getPermissions_0(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

