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
// jclass UserEmailEventsConfigurationView extends Object implements DomNodeInterface
// jfield UserEmailEventsConfigurationView logUtil commonStrings userEmailEventsConfigurationInterface
var UserEmailEventsConfigurationView__sinit int64 = 0
func UserEmailEventsConfigurationView__clinit() int64 {
	if (UserEmailEventsConfigurationView__sinit != 0) {
		return 0
	}
	UserEmailEventsConfigurationView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UserEmailEventsConfigurationView__initFields(this int64) int64 {
	UserEmailEventsConfigurationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfigurationView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserEmailEventsConfigurationView__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfigurationView__initFields(this)
	UserEmailEventsConfigurationView__uset_userEmailEventsConfigurationInterface(this, UserEmailEventsConfiguration__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_childNodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_childNodeList
	if (jexc != 0) {
		return 0
	}
	var l_emailEventConfigurationNodeVector int64 = DomSearchHelper__s_getAllNodesNoThrow_2__hSO(UserEmailEventConfigurationData__sget_NAME(), l_childNodeList)
	_ = l_emailEventConfigurationNodeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_emailEventConfigurationNodeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69887 bool = true
		_ = jfirst_N69887
		for {
			if (!jfirst_N69887) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69887 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userEmailConfigurationNode int64 = jm_get_1__hI(l_emailEventConfigurationNodeVector, l_index)
			_ = l_userEmailConfigurationNode
			if (jexc != 0) {
				break
			}
			var l_userEmailEventConfigurationView int64 = UserEmailEventConfigurationView__new_1(l_userEmailConfigurationNode)
			_ = l_userEmailEventConfigurationView
			if (jexc != 0) {
				break
			}
			jm_addUserEmailEventConfiguration_1__hU(UserEmailEventsConfigurationView__uget_userEmailEventsConfigurationInterface(this), jm_getUserEmailEventConfigurationInterface_0(l_userEmailEventConfigurationView))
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
func UserEmailEventsConfigurationView__new_1(p_node int64) int64 {
	UserEmailEventsConfigurationView__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfigurationView, jsize_UserEmailEventsConfigurationView)
	_ = this
	UserEmailEventsConfigurationView__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventsConfigurationView__init_b_1(this int64, p_userEmailEventsConfigurationInterface int64) int64 {
	var l_userEmailEventsConfigurationInterface int64 = p_userEmailEventsConfigurationInterface
	_ = l_userEmailEventsConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailEventsConfigurationView__initFields(this)
	UserEmailEventsConfigurationView__uset_userEmailEventsConfigurationInterface(this, l_userEmailEventsConfigurationInterface)
	return 0
	return 0
}
func UserEmailEventsConfigurationView__new_b_1(p_userEmailEventsConfigurationInterface int64) int64 {
	UserEmailEventsConfigurationView__clinit()
	var this int64 = jnew(jcid_UserEmailEventsConfigurationView, jsize_UserEmailEventsConfigurationView)
	_ = this
	UserEmailEventsConfigurationView__init_b_1(this, p_userEmailEventsConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserEmailEventsConfigurationView__m_getUserEmailEventsConfigurationInterface_0(this int64) int64 {
	return UserEmailEventsConfigurationView__uget_userEmailEventsConfigurationInterface(this)
	return 0
	return 0
}
func UserEmailEventsConfigurationView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_userEmailConfigurationMapping int64 = UserEmailEventsConfigurationMapping__new_1(UserEmailEventsConfigurationView__uget_userEmailEventsConfigurationInterface(this))
	_ = l_userEmailConfigurationMapping
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, UserEmailEventsConfigurationData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_emailEventHashMap int64 = jm_getEventConfigurationHashMap_0(jm_getUserEmailEventsConfigurationInterface_0(this))
	_ = l_emailEventHashMap
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(l_emailEventHashMap)
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(UserEmailEventsConfigurationView__uget_logUtil(this), jr_concat(jr_literal(&jls_b907c62cb9c2, "Number Of Email Events Specified in file: "), jr_strOfLong(jm_size_0(l_set))), this, jgetf_CONSTRUCTOR(UserEmailEventsConfigurationView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_eventNameArray int64 = jm_toArray_0(l_set)
	_ = l_eventNameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_eventNameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70731 bool = true
		_ = jfirst_N70731
		for {
			if (!jfirst_N70731) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70731 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_eventName int64 = jr_aget(l_eventNameArray, l_index)
			_ = l_eventName
			if (jexc != 0) {
				break
			}
			var l_userEmailEventsConfigurationInterface int64 = jm_get_1__hS(l_emailEventHashMap, l_eventName)
			_ = l_userEmailEventsConfigurationInterface
			if (jexc != 0) {
				break
			}
			var l_userEmailEventConfigurationView int64 = UserEmailEventConfigurationView__new_1(l_userEmailEventsConfigurationInterface)
			_ = l_userEmailEventConfigurationView
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_userEmailEventConfigurationView, l_document))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_b907c62cb9c2 int64 = 0

