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
// jpackage org.allbinary.business.context
// jclass AbContext extends Object
// jfield AbContext logUtil commonStrings propertiesHashMap pageContext
var AbContext__sinit int64 = 0
func AbContext__clinit() int64 {
	if (AbContext__sinit != 0) {
		return 0
	}
	AbContext__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbContext__initFields(this int64) int64 {
	AbContext__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbContext__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbContext__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbContext__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(AbContext__uget_logUtil(this), jr_concat(jr_literal(&jls_ed07395e1250, "Properties HashMap: "), jm_toString_0(l_propertiesHashMap)), this, jgetf_CONSTRUCTOR(AbContext__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	AbContext__uset_propertiesHashMap(this, l_propertiesHashMap)
	AbContext__uset_pageContext(this, l_pageContext)
	return 0
	return 0
}
func AbContext__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	AbContext__clinit()
	var this int64 = jnew(jcid_AbContext, jsize_AbContext)
	_ = this
	AbContext__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbContext__m_getWeblisketSession_0(this int64) int64 {
	return WeblisketSession__new_2(AbContext__uget_propertiesHashMap(this), AbContext__uget_pageContext(this))
	return 0
	return 0
}
func AbContext__m_getPageContext_0(this int64) int64 {
	return AbContext__uget_pageContext(this)
	return 0
	return 0
}
func AbContext__m_getPropertiesHashMap_0(this int64) int64 {
	return AbContext__uget_propertiesHashMap(this)
	return 0
	return 0
}
var jls_ed07395e1250 int64 = 0

