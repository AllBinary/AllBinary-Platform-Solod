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
// jpackage org.allbinary.logic.visual.dhtml.html.table
// jclass HtmlCell extends HtmlTag
// jfield HtmlCell END START ENDTAG HEIGHT WIDTH height width before body after
var HtmlCell__sinit int64 = 0
func HtmlCell__clinit() int64 {
	if (HtmlCell__sinit != 0) {
		return 0
	}
	HtmlCell__sinit = 1
	HtmlTag__clinit()
	return 0
	return 0
}
func HtmlCell__initFields(this int64) int64 {
	HtmlCell__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_START(this, jr_literal(&jls_e75f305efbb0, "<td "))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_ENDTAG(this, jr_literal(&jls_918286e3af1a, "</td>"))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_HEIGHT(this, jr_literal(&jls_c36cb6d1b635, "height"))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_WIDTH(this, jr_literal(&jls_5a9b3a0a0555, "width"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlCell__init_4(this int64, p_before int64, p_width int64, p_height int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_after int64 = p_after
	_ = l_after
	HtmlTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlCell__initFields(this)
	HtmlCell__uset_before(this, jr_newString1(l_before))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_after(this, jr_newString1(l_after))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_height(this, jr_newString1(l_height))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__uset_width(this, jr_newString1(l_width))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__u_addAttribute_2__hSS(this, HtmlCell__uget_HEIGHT(this), HtmlCell__uget_height(this))
	if (jexc != 0) {
		return 0
	}
	HtmlCell__u_addAttribute_2__hSS(this, HtmlCell__uget_WIDTH(this), HtmlCell__uget_width(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlCell__new_4(p_before int64, p_width int64, p_height int64, p_after int64) int64 {
	HtmlCell__clinit()
	var this int64 = jnew(jcid_HtmlCell, jsize_HtmlCell)
	_ = this
	HtmlCell__init_4(this, p_before, p_width, p_height, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlCell__m_addText_1__pS(this int64, p_body int64) int64 {
	var l_body int64 = p_body
	_ = l_body
	HtmlCell__uset_body(this, l_body)
	return 0
	return 0
}
func HtmlCell__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_attributeKeys int64 = jm_toArray_0(jm_keySet_0(HtmlCell__uget_otherAttributes(this)))
	_ = l_attributeKeys
	if (jexc != 0) {
		return 0
	}
	var l_attributeSize int64 = jr_alen(l_attributeKeys)
	_ = l_attributeSize
	l_result = HtmlCell__uget_before(this)
	l_result = jr_concat(l_result, HtmlCell__uget_START(this))
	l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N67293 bool = true
		_ = jfirst_N67293
		for {
			if (!jfirst_N67293) {
				l_i = ji((l_i + 1))
			}
			jfirst_N67293 = false
			if (!jt(jb((l_i < l_attributeSize)))) {
				break
			}
			var l_key int64 = jr_aget(l_attributeKeys, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(HtmlCell__uget_otherAttributes(this), l_key)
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
	l_result = jr_concat(l_result, HtmlCell__uget_END(this))
	l_result = jr_concat(l_result, HtmlCell__uget_body(this))
	l_result = jr_concat(l_result, HtmlCell__uget_ENDTAG(this))
	l_result = jr_concat(l_result, HtmlCell__uget_after(this))
	return l_result
	return 0
	return 0
}
var jls_536e5a433e1e int64 = 0
var jls_e75f305efbb0 int64 = 0
var jls_918286e3af1a int64 = 0
var jls_c36cb6d1b635 int64 = 0
var jls_5a9b3a0a0555 int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_16c7651e5130 int64 = 0

