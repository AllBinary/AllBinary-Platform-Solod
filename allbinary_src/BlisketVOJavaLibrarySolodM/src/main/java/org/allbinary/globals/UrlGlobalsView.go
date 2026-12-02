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
// jpackage org.allbinary.globals
// jclass UrlGlobalsView extends Object implements DomNodeInterface
var UrlGlobalsView__sinit int64 = 0
func UrlGlobalsView__clinit() int64 {
	if (UrlGlobalsView__sinit != 0) {
		return 0
	}
	UrlGlobalsView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func UrlGlobalsView__initFields(this int64) int64 {
	return 0
	return 0
}
func UrlGlobalsView__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UrlGlobalsView__initFields(this)
	return 0
	return 0
}
func UrlGlobalsView__new_0() int64 {
	UrlGlobalsView__clinit()
	var this int64 = jnew(jcid_UrlGlobalsView, jsize_UrlGlobalsView)
	_ = this
	UrlGlobalsView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UrlGlobalsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, UrlGlobalsData__sget_WEBAPPPATH(), jm_getWebappPath_0(UrlGlobalsView__uget_URLGLOBALS(this)))
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, UrlGlobalsData__sget_NAME(), l_hashMap)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

