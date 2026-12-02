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
// jpackage org.allbinary.logic.communication.smtp.configuration.user
// jclass UserEmailConfigurationView extends Object implements DomNodeInterface
// jfield UserEmailConfigurationView logUtil commonStrings userEmailConfigurationInterface
var UserEmailConfigurationView__sinit int64 = 0
func UserEmailConfigurationView__clinit() int64 {
	if (UserEmailConfigurationView__sinit != 0) {
		return 0
	}
	UserEmailConfigurationView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailConfigurationView__initFields(this int64) int64 {
	UserEmailConfigurationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEmailConfigurationView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailConfigurationView__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailConfigurationView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailConfigurationView__uget_logUtil(this), jgetf_CONSTRUCTOR(UserEmailConfigurationView__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(UserEmailConfigurationView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	UserEmailConfigurationView__uset_userEmailConfigurationInterface(this, UserEmailConfiguration__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_childNodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_childNodeList
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventsConfigurationNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSO(UserEmailEventsConfigurationData__sget_NAME(), l_childNodeList)
	_ = l_userEmailEventsConfigurationNode
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventsConfigurationView int64 = UserEmailEventsConfigurationView__new_1(l_userEmailEventsConfigurationNode)
	_ = l_userEmailEventsConfigurationView
	if (jexc != 0) {
		return 0
	}
	jm_setUserEmailEventsConfigurationInterface_1__hU(UserEmailConfigurationView__uget_userEmailConfigurationInterface(this), jm_getUserEmailEventsConfigurationInterface_0(l_userEmailEventsConfigurationView))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailConfigurationView__new_1(p_node int64) int64 {
	UserEmailConfigurationView__clinit()
	var this int64 = jnew(jcid_UserEmailConfigurationView, jsize_UserEmailConfigurationView)
	_ = this
	UserEmailConfigurationView__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailConfigurationView__init_b_1(this int64, p_userEmailConfigurationInterface int64) int64 {
	var l_userEmailConfigurationInterface int64 = p_userEmailConfigurationInterface
	_ = l_userEmailConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailConfigurationView__initFields(this)
	UserEmailConfigurationView__uset_userEmailConfigurationInterface(this, l_userEmailConfigurationInterface)
	return 0
	return 0
}
func UserEmailConfigurationView__new_b_1(p_userEmailConfigurationInterface int64) int64 {
	UserEmailConfigurationView__clinit()
	var this int64 = jnew(jcid_UserEmailConfigurationView, jsize_UserEmailConfigurationView)
	_ = this
	UserEmailConfigurationView__init_b_1(this, p_userEmailConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailConfigurationView__m_getEmailConfigurationInterface_0(this int64) int64 {
	return UserEmailConfigurationView__uget_userEmailConfigurationInterface(this)
	return 0
	return 0
}
func UserEmailConfigurationView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_emailConfigurationMapping int64 = UserEmailConfigurationMapping__new_1(UserEmailConfigurationView__uget_userEmailConfigurationInterface(this))
	_ = l_emailConfigurationMapping
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_toHashMap_0(l_emailConfigurationMapping)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, UserEmailConfigurationData__sget_NAME(), l_hashMap)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_userEmailConfigurationInterface int64 = jm_getEmailConfigurationInterface_0(this)
	_ = l_userEmailConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventsConfigurationInterface int64 = jm_getUserEmailEventsConfigurationInterface_0(l_userEmailConfigurationInterface)
	_ = l_userEmailEventsConfigurationInterface
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventsConfigurationView int64 = UserEmailEventsConfigurationView__new_1(l_userEmailEventsConfigurationInterface)
	_ = l_userEmailEventsConfigurationView
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_userEmailEventsConfigurationView, l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

