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
// jpackage org.allbinary.logic.visual.dhtml.style.css.property
// jclass CssProperty extends Object implements DomNodeInterface
// jfield CssProperty logUtil propertyName cssPropertyValues
var CssProperty__sinit int64 = 0
func CssProperty__clinit() int64 {
	if (CssProperty__sinit != 0) {
		return 0
	}
	CssProperty__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CssProperty__initFields(this int64) int64 {
	CssProperty__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssProperty__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssProperty__initFields(this)
	CssProperty__uset_propertyName(this, l_name)
	CssProperty__uset_cssPropertyValues(this, CssPropertyValues__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssProperty__new_1(p_name int64) int64 {
	CssProperty__clinit()
	var this int64 = jnew(jcid_CssProperty, jsize_CssProperty)
	_ = this
	CssProperty__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssProperty__init_b_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssProperty__initFields(this)
	var l_propertyNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_node))
	_ = l_propertyNode
	if (jexc != 0) {
		return 0
	}
	CssProperty__uset_propertyName(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_propertyNode))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STYLE(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CssProperty__uget_logUtil(this), jr_concat(jr_literal(&jls_06c189f44fdc, "Name: "), jm_getName_0(this)), this, jr_literal(&jls_d6c890dfd81c, "CssProperty()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_propertyValuesNode int64 = DomSearchHelper__s_getNode_2__hUU(jgetf_VALUES(CssPropertyData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_propertyValuesNode
	if (jexc != 0) {
		return 0
	}
	CssProperty__uset_cssPropertyValues(this, CssPropertyValues__new_1(l_propertyValuesNode))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssProperty__new_b_1(p_node int64) int64 {
	CssProperty__clinit()
	var this int64 = jnew(jcid_CssProperty, jsize_CssProperty)
	_ = this
	CssProperty__init_b_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssProperty__m_getName_0(this int64) int64 {
	return CssProperty__uget_propertyName(this)
	return 0
	return 0
}
func CssProperty__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(CssPropertyData__s_getInstance_0()), CssProperty__uget_propertyName(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func CssProperty__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMap_0(this)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CssProperty__uget_logUtil(this), jr_concat(jr_literal(&jls_a2b9ed7c549c, "CssView HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(CssPropertyData__s_getInstance_0()), CssProperty__uget_propertyName(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(CssProperty__uget_cssPropertyValues(this), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_06c189f44fdc int64 = 0
var jls_d6c890dfd81c int64 = 0
var jls_a2b9ed7c549c int64 = 0
var jls_e6b273956054 int64 = 0

