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
// jclass CssPropertyView extends Object implements DomNodeInterface
// jfield CssPropertyView commonStrings cssProperty
var CssPropertyView__sinit int64 = 0
func CssPropertyView__clinit() int64 {
	if (CssPropertyView__sinit != 0) {
		return 0
	}
	CssPropertyView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CssPropertyView__initFields(this int64) int64 {
	CssPropertyView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyView__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyView__initFields(this)
	CssPropertyView__uset_cssProperty(this, CssProperty__new_1(l_name))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyView__new_1(p_name int64) int64 {
	CssPropertyView__clinit()
	var this int64 = jnew(jcid_CssPropertyView, jsize_CssPropertyView)
	_ = this
	CssPropertyView__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertyView__init_b_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyView__initFields(this)
	CssPropertyView__uset_cssProperty(this, CssProperty__new_1(l_node))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyView__new_b_1(p_node int64) int64 {
	CssPropertyView__clinit()
	var this int64 = jnew(jcid_CssPropertyView, jsize_CssPropertyView)
	_ = this
	CssPropertyView__init_b_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertyView__init_c_1(this int64, p_cssProperty int64) int64 {
	var l_cssProperty int64 = p_cssProperty
	_ = l_cssProperty
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyView__initFields(this)
	CssPropertyView__uset_cssProperty(this, l_cssProperty)
	return 0
	return 0
}
func CssPropertyView__new_c_1(p_cssProperty int64) int64 {
	CssPropertyView__clinit()
	var this int64 = jnew(jcid_CssPropertyView, jsize_CssPropertyView)
	_ = this
	CssPropertyView__init_c_1(this, p_cssProperty)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertyView__m_getProperty_0(this int64) int64 {
	return CssPropertyView__uget_cssProperty(this)
	return 0
	return 0
}
func CssPropertyView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return jm_toXmlNode_1__hO(CssPropertyView__uget_cssProperty(this), l_document)
	return 0
	return 0
}

