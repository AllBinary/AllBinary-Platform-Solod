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
// jclass HtmlTable extends HtmlTag
// jfield HtmlTable END START ENDTAG CLASS DIRECTION ID LANG UNITS BORDER CELLPADDING CELLSPACING COLS FLOAT FRAME RULES STYLE BORDERCOLLAPSE numberOfColumns before border cellpadding cellspacing style name after htmlRowsVector
var HtmlTable__sinit int64 = 0
func HtmlTable__clinit() int64 {
	if (HtmlTable__sinit != 0) {
		return 0
	}
	HtmlTable__sinit = 1
	HtmlTag__clinit()
	return 0
	return 0
}
func HtmlTable__initFields(this int64) int64 {
	HtmlTable__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_START(this, jr_literal(&jls_72bfa90191e7, "<table "))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_ENDTAG(this, jr_literal(&jls_332bce48e23d, "</table>"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_CLASS(this, jr_literal(&jls_0cd7ee729077, "class"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_DIRECTION(this, jr_literal(&jls_da36bd29ea9b, "dir"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_ID(this, jr_literal(&jls_939140d6406c, "id"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_LANG(this, jr_literal(&jls_51226b73dc5b, "lang"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_UNITS(this, jr_literal(&jls_8ea649386c5b, "units"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_BORDER(this, jr_literal(&jls_1bfb06a76066, "border"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_CELLPADDING(this, jr_literal(&jls_8f43195d2873, "cellpadding"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_CELLSPACING(this, jr_literal(&jls_6ce182c8fb10, "cellspacing"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_COLS(this, jr_literal(&jls_8ee2e934cd4e, "cols"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_FLOAT(this, jr_literal(&jls_50a6b9db85da, "float"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_FRAME(this, jr_literal(&jls_5c75529f608c, "frame"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_RULES(this, jr_literal(&jls_c1ce4d7e3cbd, "rules"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_STYLE(this, jr_literal(&jls_4ab9cfe1a74d, "style"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_BORDERCOLLAPSE(this, jr_literal(&jls_4ae6c5ba06f8, "border-collapse: collapse"))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__uset_numberOfColumns(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTable__init_4(this int64, p_before int64, p_cellpadding int64, p_cellspacing int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_cellpadding int64 = p_cellpadding
	_ = l_cellpadding
	var l_cellspacing int64 = p_cellspacing
	_ = l_cellspacing
	var l_after int64 = p_after
	_ = l_after
	HtmlTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlTable__initFields(this)
	HtmlTable__uset_before(this, l_before)
	HtmlTable__uset_cellpadding(this, l_cellpadding)
	HtmlTable__uset_cellspacing(this, l_cellspacing)
	HtmlTable__uset_after(this, l_after)
	HtmlTable__uset_htmlRowsVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	HtmlTable__u_addAttribute_2__hSS(this, HtmlTable__uget_BORDER(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__u_addAttribute_2__hSS(this, HtmlTable__uget_CELLPADDING(this), HtmlTable__uget_cellpadding(this))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__u_addAttribute_2__hSS(this, HtmlTable__uget_CELLSPACING(this), HtmlTable__uget_cellspacing(this))
	if (jexc != 0) {
		return 0
	}
	HtmlTable__u_addAttribute_2__hSS(this, HtmlTable__uget_STYLE(this), HtmlTable__uget_BORDERCOLLAPSE(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTable__new_4(p_before int64, p_cellpadding int64, p_cellspacing int64, p_after int64) int64 {
	HtmlTable__clinit()
	var this int64 = jnew(jcid_HtmlTable, jsize_HtmlTable)
	_ = this
	HtmlTable__init_4(this, p_before, p_cellpadding, p_cellspacing, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlTable__m_addRow_1__pO(this int64, p_htmlRow int64) int64 {
	var l_htmlRow int64 = p_htmlRow
	_ = l_htmlRow
	if jt(jb((HtmlTable__uget_numberOfColumns(this) < jm_getNumberOfColumns_0(l_htmlRow)))) {
		HtmlTable__uset_numberOfColumns(this, jm_getNumberOfColumns_0(l_htmlRow))
		if (jexc != 0) {
			return 0
		}
	}
	jm_add_1__hO(HtmlTable__uget_htmlRowsVector(this), l_htmlRow)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTable__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_attributeKeys int64 = jm_toArray_0(jm_keySet_0(HtmlTable__uget_otherAttributes(this)))
	_ = l_attributeKeys
	if (jexc != 0) {
		return 0
	}
	l_result = HtmlTable__uget_before(this)
	l_result = jr_concat(l_result, HtmlTable__uget_START(this))
	l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N69551 bool = true
		_ = jfirst_N69551
		for {
			if (!jfirst_N69551) {
				l_i = ji((l_i + 1))
			}
			jfirst_N69551 = false
			if (!jt(jb((l_i < jr_alen(l_attributeKeys))))) {
				break
			}
			var l_key int64 = jr_aget(l_attributeKeys, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(HtmlTable__uget_otherAttributes(this), l_key)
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
	l_result = jr_concat(l_result, HtmlTable__uget_END(this))
	var l_size int64 = jm_size_0(HtmlTable__uget_htmlRowsVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N70003 bool = true
		_ = jfirst_N70003
		for {
			if (!jfirst_N70003) {
				l_i = ji((l_i + 1))
			}
			jfirst_N70003 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			l_result = jr_concat(l_result, jm_toString_0(jm_get_1__hI(HtmlTable__uget_htmlRowsVector(this), l_i)))
			if (jexc != 0) {
				break
			}
			l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
		}
	}
	if (jexc != 0) {
		return 0
	}
	l_result = jr_concat(l_result, HtmlTable__uget_ENDTAG(this))
	l_result = jr_concat(l_result, HtmlTable__uget_after(this))
	return l_result
	return 0
	return 0
}
var jls_536e5a433e1e int64 = 0
var jls_72bfa90191e7 int64 = 0
var jls_332bce48e23d int64 = 0
var jls_0cd7ee729077 int64 = 0
var jls_da36bd29ea9b int64 = 0
var jls_939140d6406c int64 = 0
var jls_51226b73dc5b int64 = 0
var jls_8ea649386c5b int64 = 0
var jls_1bfb06a76066 int64 = 0
var jls_8f43195d2873 int64 = 0
var jls_6ce182c8fb10 int64 = 0
var jls_8ee2e934cd4e int64 = 0
var jls_50a6b9db85da int64 = 0
var jls_5c75529f608c int64 = 0
var jls_c1ce4d7e3cbd int64 = 0
var jls_4ab9cfe1a74d int64 = 0
var jls_4ae6c5ba06f8 int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_16c7651e5130 int64 = 0

