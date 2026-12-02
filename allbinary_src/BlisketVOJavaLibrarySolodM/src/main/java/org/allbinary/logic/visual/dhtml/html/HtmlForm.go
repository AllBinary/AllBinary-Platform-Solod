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
// jpackage org.allbinary.logic.visual.dhtml.html
// jclass HtmlForm extends Object
// jfield HtmlForm FORMBEGIN END FORMEND ACTION GET POST METHODS METHOD method action inputs
var HtmlForm__sinit int64 = 0
func HtmlForm__clinit() int64 {
	if (HtmlForm__sinit != 0) {
		return 0
	}
	HtmlForm__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func HtmlForm__initFields(this int64) int64 {
	HtmlForm__uset_FORMBEGIN(this, jr_literal(&jls_2332b0ed8dd3, "<form "))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_FORMEND(this, jr_literal(&jls_b7426c5d3d24, "</form>"))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_ACTION(this, jr_literal(&jls_cde38ad8805a, "ACTION=\""))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_GET(this, jr_literal(&jls_744435442ac2, "GET\""))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_POST(this, jr_literal(&jls_5917587f5870, "POST\""))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_METHODS(this, jr_aput(jr_aput(jr_newArray(2), 0, HtmlForm__uget_GET(this)), 1, HtmlForm__uget_POST(this)))
	if (jexc != 0) {
		return 0
	}
	HtmlForm__uset_METHOD(this, jr_literal(&jls_d78e4183cd1b, "METHOD=\""))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlForm__init_1(this int64, p_action int64) int64 {
	var l_action int64 = p_action
	_ = l_action
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlForm__initFields(this)
	HtmlForm__uset_action(this, l_action)
	HtmlForm__uset_inputs(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlForm__new_1(p_action int64) int64 {
	HtmlForm__clinit()
	var this int64 = jnew(jcid_HtmlForm, jsize_HtmlForm)
	_ = this
	HtmlForm__init_1(this, p_action)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlForm__m_setPost_0(this int64) int64 {
	HtmlForm__uset_method(this, HtmlForm__uget_POST(this))
	return 0
	return 0
}
func HtmlForm__m_setGet_0(this int64) int64 {
	HtmlForm__uset_method(this, HtmlForm__uget_GET(this))
	return 0
	return 0
}
func HtmlForm__m_addInput_1__pO(this int64, p_htmlInput int64) int64 {
	var l_htmlInput int64 = p_htmlInput
	_ = l_htmlInput
	jm_add_1__hO(HtmlForm__uget_inputs(this), l_htmlInput)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlForm__m_addTable_1__pO(this int64, p_htmlTable int64) int64 {
	var l_htmlTable int64 = p_htmlTable
	_ = l_htmlTable
	jm_add_1__hO(HtmlForm__uget_inputs(this), l_htmlTable)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlForm__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_inputArray int64 = jm_toArray_0(HtmlForm__uget_inputs(this))
	_ = l_inputArray
	if (jexc != 0) {
		return 0
	}
	var l_inputSize int64 = jr_alen(l_inputArray)
	_ = l_inputSize
	l_result = HtmlForm__uget_FORMBEGIN(this)
	l_result = jr_concat(l_result, HtmlForm__uget_METHOD(this))
	l_result = jr_concat(l_result, HtmlForm__uget_method(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	l_result = jr_concat(l_result, HtmlForm__uget_ACTION(this))
	l_result = jr_concat(l_result, HtmlForm__uget_action(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	l_result = jr_concat(l_result, HtmlForm__uget_END(this))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N69034 bool = true
		_ = jfirst_N69034
		for {
			if (!jfirst_N69034) {
				l_i = ji((l_i + 1))
			}
			jfirst_N69034 = false
			if (!jt(jb((l_i < l_inputSize)))) {
				break
			}
			l_result = jr_concat(l_result, jm_toString_0(jr_aget(l_inputArray, l_i)))
			if (jexc != 0) {
				break
			}
			l_result = jr_concat(l_result, jr_literal(&jls_fcc3d7489d15, " "))
		}
	}
	if (jexc != 0) {
		return 0
	}
	l_result = jr_concat(l_result, HtmlForm__uget_FORMEND(this))
	return l_result
	return 0
	return 0
}
var jls_2332b0ed8dd3 int64 = 0
var jls_536e5a433e1e int64 = 0
var jls_b7426c5d3d24 int64 = 0
var jls_cde38ad8805a int64 = 0
var jls_744435442ac2 int64 = 0
var jls_5917587f5870 int64 = 0
var jls_d78e4183cd1b int64 = 0
var jls_16c7651e5130 int64 = 0
var jls_fcc3d7489d15 int64 = 0

