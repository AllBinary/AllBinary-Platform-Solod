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
// jpackage admin.taghelpers
// jclass BasicTextEmailHelper extends TagHelper
// jfield BasicTextEmailHelper abeClientInformation hashMap pageContext
var BasicTextEmailHelper__sinit int64 = 0
func BasicTextEmailHelper__clinit() int64 {
	if (BasicTextEmailHelper__sinit != 0) {
		return 0
	}
	BasicTextEmailHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func BasicTextEmailHelper__initFields(this int64) int64 {
	BasicTextEmailHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTextEmailHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicTextEmailHelper__initFields(this)
	BasicTextEmailHelper__uset_pageContext(this, l_pageContext)
	BasicTextEmailHelper__uset_hashMap(this, l_hashMap)
	return 0
	return 0
}
func BasicTextEmailHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	BasicTextEmailHelper__clinit()
	var this int64 = jnew(jcid_BasicTextEmailHelper, jsize_BasicTextEmailHelper)
	_ = this
	BasicTextEmailHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicTextEmailHelper__m_send_0(this int64) int64 {
	var l_adminEmailSubject int64 = jm_get_1__hS(BasicTextEmailHelper__uget_hashMap(this), jr_literal(&jls_2d02e0d22eb6, "Subject"))
	_ = l_adminEmailSubject
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailTextBody int64 = jm_get_1__hS(BasicTextEmailHelper__uget_hashMap(this), jr_literal(&jls_6da68a18b05b, "Body"))
	_ = l_adminEmailTextBody
	if (jexc != 0) {
		return 0
	}
	var l_adminBasicEmailInfo int64 = AdminEmailInfo__new_2(l_adminEmailSubject, l_adminEmailTextBody)
	_ = l_adminBasicEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailInfo int64 = EmailInfo__new_1(l_adminBasicEmailInfo)
	_ = l_adminEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_adminUserEmailEventHandler int64 = jm_getInstance_2__hOU(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), BasicTextEmailHelper__uget_abeClientInformation(this), UserEmailEventNameData__sget_INSTALLER())
	_ = l_adminUserEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_adminUserEmailEventHandler, UserEmailEventNameData__sget_INSTALLER(), l_adminEmailInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2d02e0d22eb6 int64 = 0
var jls_6da68a18b05b int64 = 0

