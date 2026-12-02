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
// jpackage org.allbinary.logic.visual.dhtml.html.head.meta
// jclass HtmlMetaAttributeData extends Object
// jfield HtmlMetaAttributeData id name
var HtmlMetaAttributeData__sinit int64 = 0
func HtmlMetaAttributeData__clinit() int64 {
	if (HtmlMetaAttributeData__sinit != 0) {
		return 0
	}
	HtmlMetaAttributeData__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func HtmlMetaAttributeData__initFields(this int64) int64 {
	return 0
	return 0
}
func HtmlMetaAttributeData__init_2(this int64, p_id int64, p_value int64) int64 {
	var l_id int64 = p_id
	_ = l_id
	var l_value int64 = p_value
	_ = l_value
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlMetaAttributeData__initFields(this)
	HtmlMetaAttributeData__uset_name(this, l_value)
	HtmlMetaAttributeData__uset_id(this, l_id)
	return 0
	return 0
}
func HtmlMetaAttributeData__new_2(p_id int64, p_value int64) int64 {
	HtmlMetaAttributeData__clinit()
	var this int64 = jnew(jcid_HtmlMetaAttributeData, jsize_HtmlMetaAttributeData)
	_ = this
	HtmlMetaAttributeData__init_2(this, p_id, p_value)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlMetaAttributeData__m_equals_1__pO(this int64, p_htmlMetaAttributeData int64) int64 {
	var l_htmlMetaAttributeData int64 = p_htmlMetaAttributeData
	_ = l_htmlMetaAttributeData
	if jt(jb((jgetf_id(l_htmlMetaAttributeData) == HtmlMetaAttributeData__uget_id(this)))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func HtmlMetaAttributeData__m_toString_0(this int64) int64 {
	return HtmlMetaAttributeData__uget_name(this)
	return 0
	return 0
}

