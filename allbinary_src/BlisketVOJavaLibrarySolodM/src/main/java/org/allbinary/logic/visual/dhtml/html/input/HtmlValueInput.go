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
// jpackage org.allbinary.logic.visual.dhtml.html.input
// jclass HtmlValueInput extends HtmlInput
// jfield HtmlValueInput value VALUE
var HtmlValueInput__sinit int64 = 0
func HtmlValueInput__clinit() int64 {
	if (HtmlValueInput__sinit != 0) {
		return 0
	}
	HtmlValueInput__sinit = 1
	HtmlInput__clinit()
	return 0
	return 0
}
func HtmlValueInput__initFields(this int64) int64 {
	HtmlValueInput__uset_VALUE(this, jr_literal(&jls_e371e7390ca9, "VALUE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlValueInput__init_5(this int64, p_before int64, p_type int64, p_name int64, p_value int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_type int64 = p_type
	_ = l_type
	var l_name int64 = p_name
	_ = l_name
	var l_value int64 = p_value
	_ = l_value
	var l_after int64 = p_after
	_ = l_after
	HtmlInput__init_4(this, l_before, l_type, l_name, l_after)
	if (jexc != 0) {
		return 0
	}
	HtmlValueInput__initFields(this)
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	HtmlValueInput__uset_value(this, jgetf_EMPTY_STRING(l_stringUtil))
	HtmlValueInput__u_addAttribute_2__hSS(this, HtmlValueInput__uget_VALUE(this), l_value)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlValueInput__new_5(p_before int64, p_type int64, p_name int64, p_value int64, p_after int64) int64 {
	HtmlValueInput__clinit()
	var this int64 = jnew(jcid_HtmlValueInput, jsize_HtmlValueInput)
	_ = this
	HtmlValueInput__init_5(this, p_before, p_type, p_name, p_value, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_e371e7390ca9 int64 = 0

