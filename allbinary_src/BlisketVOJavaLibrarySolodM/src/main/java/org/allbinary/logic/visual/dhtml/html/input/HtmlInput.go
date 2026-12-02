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
// jclass HtmlInput extends HtmlTag
// jfield HtmlInput END STARTINPUT ENDINPUT TYPE NAME before type name after
var HtmlInput__sinit int64 = 0
func HtmlInput__clinit() int64 {
	if (HtmlInput__sinit != 0) {
		return 0
	}
	HtmlInput__sinit = 1
	HtmlTag__clinit()
	return 0
	return 0
}
func HtmlInput__initFields(this int64) int64 {
	HtmlInput__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlInput__uset_STARTINPUT(this, jr_literal(&jls_3e64e7c70b56, "<INPUT "))
	if (jexc != 0) {
		return 0
	}
	HtmlInput__uset_ENDINPUT(this, jr_literal(&jls_5bc909556f3b, "</INPUT>"))
	if (jexc != 0) {
		return 0
	}
	HtmlInput__uset_TYPE(this, jr_literal(&jls_6d664d231c19, "TYPE=\""))
	if (jexc != 0) {
		return 0
	}
	HtmlInput__uset_NAME(this, jr_literal(&jls_7e05ecbfb78d, "NAME=\""))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlInput__init_4(this int64, p_before int64, p_type int64, p_name int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_type int64 = p_type
	_ = l_type
	var l_name int64 = p_name
	_ = l_name
	var l_after int64 = p_after
	_ = l_after
	HtmlTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlInput__initFields(this)
	HtmlInput__uset_before(this, l_before)
	HtmlInput__uset_type(this, l_type)
	HtmlInput__uset_name(this, l_name)
	HtmlInput__uset_after(this, l_after)
	return 0
	return 0
}
func HtmlInput__new_4(p_before int64, p_type int64, p_name int64, p_after int64) int64 {
	HtmlInput__clinit()
	var this int64 = jnew(jcid_HtmlInput, jsize_HtmlInput)
	_ = this
	HtmlInput__init_4(this, p_before, p_type, p_name, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlInput__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_attributeKeys int64 = jm_toArray_0(jm_keySet_0(HtmlInput__uget_otherAttributes(this)))
	_ = l_attributeKeys
	if (jexc != 0) {
		return 0
	}
	var l_attributeSize int64 = jr_alen(l_attributeKeys)
	_ = l_attributeSize
	l_result = HtmlInput__uget_before(this)
	l_result = jr_concat(l_result, HtmlInput__uget_STARTINPUT(this))
	l_result = jr_concat(l_result, HtmlInput__uget_TYPE(this))
	l_result = jr_concat(l_result, HtmlInput__uget_type(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	l_result = jr_concat(l_result, HtmlInput__uget_NAME(this))
	l_result = jr_concat(l_result, HtmlInput__uget_name(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N67178 bool = true
		_ = jfirst_N67178
		for {
			if (!jfirst_N67178) {
				l_i = ji((l_i + 1))
			}
			jfirst_N67178 = false
			if (!jt(jb((l_i < l_attributeSize)))) {
				break
			}
			var l_key int64 = jr_aget(l_attributeKeys, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(HtmlInput__uget_otherAttributes(this), l_key)
			_ = l_value
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((l_value != 0))) && jt(jb((jm_compareTo_1__hS(l_value, jgetf_EMPTY_STRING(l_stringUtil)) != 0)))))) {
				l_result = jr_concat(l_result, l_key)
				l_result = jr_concat(l_result, jr_literal(&jls_d923f13ec2bc, "=\""))
				l_result = jr_concat(l_result, l_value)
				l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	l_result = jr_concat(l_result, HtmlInput__uget_END(this))
	l_result = jr_concat(l_result, HtmlInput__uget_ENDINPUT(this))
	l_result = jr_concat(l_result, HtmlInput__uget_after(this))
	return l_result
	return 0
	return 0
}
var jls_536e5a433e1e int64 = 0
var jls_3e64e7c70b56 int64 = 0
var jls_5bc909556f3b int64 = 0
var jls_6d664d231c19 int64 = 0
var jls_7e05ecbfb78d int64 = 0
var jls_16c7651e5130 int64 = 0
var jls_d923f13ec2bc int64 = 0

