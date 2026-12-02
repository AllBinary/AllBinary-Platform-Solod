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
// jclass HtmlRow extends HtmlTag
// jfield HtmlRow END START ENDTAG numberOfColumns before after htmlCellsVector
var HtmlRow__sinit int64 = 0
func HtmlRow__clinit() int64 {
	if (HtmlRow__sinit != 0) {
		return 0
	}
	HtmlRow__sinit = 1
	HtmlTag__clinit()
	return 0
	return 0
}
func HtmlRow__initFields(this int64) int64 {
	HtmlRow__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_START(this, jr_literal(&jls_39968aa82286, "<tr "))
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_ENDTAG(this, jr_literal(&jls_4a276e2c05e2, "</tr>"))
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_numberOfColumns(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlRow__init_2(this int64, p_before int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_after int64 = p_after
	_ = l_after
	HtmlTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlRow__initFields(this)
	HtmlRow__uset_before(this, jr_newString1(l_before))
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_after(this, jr_newString1(l_after))
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_htmlCellsVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlRow__new_2(p_before int64, p_after int64) int64 {
	HtmlRow__clinit()
	var this int64 = jnew(jcid_HtmlRow, jsize_HtmlRow)
	_ = this
	HtmlRow__init_2(this, p_before, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlRow__m_addCell_1__pO(this int64, p_htmlCell int64) int64 {
	var l_htmlCell int64 = p_htmlCell
	_ = l_htmlCell
	jm_add_1__hO(HtmlRow__uget_htmlCellsVector(this), l_htmlCell)
	if (jexc != 0) {
		return 0
	}
	HtmlRow__uset_numberOfColumns(this, ji((HtmlRow__uget_numberOfColumns(this) + 1)))
	return 0
	return 0
}
func HtmlRow__m_getNumberOfColumns_0(this int64) int64 {
	return HtmlRow__uget_numberOfColumns(this)
	return 0
	return 0
}
func HtmlRow__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_attributeKeys int64 = jm_toArray_0(jm_keySet_0(HtmlRow__uget_otherAttributes(this)))
	_ = l_attributeKeys
	if (jexc != 0) {
		return 0
	}
	var l_attributeSize int64 = jr_alen(l_attributeKeys)
	_ = l_attributeSize
	var l_cellSize int64 = jm_size_0(HtmlRow__uget_htmlCellsVector(this))
	_ = l_cellSize
	if (jexc != 0) {
		return 0
	}
	l_result = HtmlRow__uget_before(this)
	l_result = jr_concat(l_result, HtmlRow__uget_START(this))
	l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68501 bool = true
		_ = jfirst_N68501
		for {
			if (!jfirst_N68501) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68501 = false
			if (!jt(jb((l_i < l_attributeSize)))) {
				break
			}
			var l_key int64 = jr_aget(l_attributeKeys, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(HtmlRow__uget_otherAttributes(this), l_key)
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
	l_result = jr_concat(l_result, HtmlRow__uget_END(this))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68896 bool = true
		_ = jfirst_N68896
		for {
			if (!jfirst_N68896) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68896 = false
			if (!jt(jb((l_i < l_cellSize)))) {
				break
			}
			l_result = jr_concat(l_result, jm_toString_0(jm_get_1__hI(HtmlRow__uget_htmlCellsVector(this), l_i)))
			if (jexc != 0) {
				break
			}
			l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
		}
	}
	if (jexc != 0) {
		return 0
	}
	l_result = jr_concat(l_result, HtmlRow__uget_ENDTAG(this))
	l_result = jr_concat(l_result, HtmlRow__uget_after(this))
	return l_result
	return 0
	return 0
}
var jls_536e5a433e1e int64 = 0
var jls_39968aa82286 int64 = 0
var jls_4a276e2c05e2 int64 = 0
var jls_fcc3d7489d15 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_16c7651e5130 int64 = 0

