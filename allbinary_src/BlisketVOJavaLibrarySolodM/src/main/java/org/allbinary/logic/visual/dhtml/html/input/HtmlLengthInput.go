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
// jclass HtmlLengthInput extends HtmlValueInput
// jfield HtmlLengthInput MAXLENGTH SIZE length size
var HtmlLengthInput__sinit int64 = 0
func HtmlLengthInput__clinit() int64 {
	if (HtmlLengthInput__sinit != 0) {
		return 0
	}
	HtmlLengthInput__sinit = 1
	HtmlValueInput__clinit()
	return 0
	return 0
}
func HtmlLengthInput__initFields(this int64) int64 {
	HtmlLengthInput__uset_MAXLENGTH(this, jr_literal(&jls_6593719faec0, "MAXLENGTH"))
	if (jexc != 0) {
		return 0
	}
	HtmlLengthInput__uset_SIZE(this, jr_literal(&jls_71c9248fa8f2, "SIZE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlLengthInput__init_5(this int64, p_before int64, p_type int64, p_name int64, p_value int64, p_after int64) int64 {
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
	HtmlValueInput__init_5(this, l_before, l_type, l_name, l_value, l_after)
	if (jexc != 0) {
		return 0
	}
	HtmlLengthInput__initFields(this)
	return 0
	return 0
}
func HtmlLengthInput__new_5(p_before int64, p_type int64, p_name int64, p_value int64, p_after int64) int64 {
	HtmlLengthInput__clinit()
	var this int64 = jnew(jcid_HtmlLengthInput, jsize_HtmlLengthInput)
	_ = this
	HtmlLengthInput__init_5(this, p_before, p_type, p_name, p_value, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlLengthInput__m_setMaxLength_1__pO(this int64, p_length int64) int64 {
	var l_length int64 = p_length
	_ = l_length
	HtmlLengthInput__uset_length(this, jr_newString1(jm_toString_0(l_length)))
	if (jexc != 0) {
		return 0
	}
	HtmlLengthInput__u_addAttribute_2__hSI(this, HtmlLengthInput__uget_MAXLENGTH(this), jr_alen(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlLengthInput__m_setSize_1__pO(this int64, p_size int64) int64 {
	var l_size int64 = p_size
	_ = l_size
	HtmlLengthInput__uset_size(this, jr_newString1(jm_toString_0(l_size)))
	if (jexc != 0) {
		return 0
	}
	HtmlLengthInput__u_addAttribute_2__hSO(this, HtmlLengthInput__uget_MAXLENGTH(this), HtmlLengthInput__uget_size(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_6593719faec0 int64 = 0
var jls_71c9248fa8f2 int64 = 0

