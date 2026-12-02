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
// jpackage org.allbinary.logic.visual.dhtml.html.select
// jclass HtmlSelect extends HtmlTag
// jfield HtmlSelect END STARTSELECT ENDSELECT SIZE NAME STARTOPTION SELETED ENDOPTION before name after size selected options multiple isMultipleSelect
var HtmlSelect__sinit int64 = 0
func HtmlSelect__clinit() int64 {
	if (HtmlSelect__sinit != 0) {
		return 0
	}
	HtmlSelect__sinit = 1
	HtmlTag__clinit()
	return 0
	return 0
}
func HtmlSelect__initFields(this int64) int64 {
	HtmlSelect__uset_END(this, jr_literal(&jls_536e5a433e1e, ">"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_STARTSELECT(this, jr_literal(&jls_5c8174111f74, "<SELECT "))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_ENDSELECT(this, jr_literal(&jls_5616db87e12f, "</SELECT>"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_SIZE(this, jr_literal(&jls_dca0406d74a7, "SIZE=\""))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_NAME(this, jr_literal(&jls_7e05ecbfb78d, "NAME=\""))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_STARTOPTION(this, jr_literal(&jls_11e301185b8a, "<OPTION"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_SELETED(this, jr_literal(&jls_f335f9ef8db0, "SELECTED"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_ENDOPTION(this, jr_literal(&jls_7f003f06715f, "</OPTION>"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_multiple(this, jr_literal(&jls_a6881eece205, "multiple"))
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__uset_isMultipleSelect(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlSelect__init_4(this int64, p_before int64, p_size int64, p_name int64, p_after int64) int64 {
	var l_before int64 = p_before
	_ = l_before
	var l_size int64 = p_size
	_ = l_size
	var l_name int64 = p_name
	_ = l_name
	var l_after int64 = p_after
	_ = l_after
	HtmlTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlSelect__initFields(this)
	HtmlSelect__uset_before(this, l_before)
	HtmlSelect__uset_size(this, l_size)
	HtmlSelect__uset_name(this, l_name)
	HtmlSelect__uset_after(this, l_after)
	HtmlSelect__uset_options(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlSelect__new_4(p_before int64, p_size int64, p_name int64, p_after int64) int64 {
	HtmlSelect__clinit()
	var this int64 = jnew(jcid_HtmlSelect, jsize_HtmlSelect)
	_ = this
	HtmlSelect__init_4(this, p_before, p_size, p_name, p_after)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlSelect__m_addOption_1__pS(this int64, p_key int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	jm_add_1__hS(HtmlSelect__uget_options(this), l_key)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlSelect__m_addOptions_1__pS(this int64, p_fileName int64) int64 {
	var l_fileName int64 = p_fileName
	_ = l_fileName
	for {
		var l_lineReader int64 = LineReader__new_1(l_fileName)
		_ = l_lineReader
		if (jexc != 0) {
			break
		}
		for jt(jm_hasNext_0(l_lineReader)) {
			var l_option int64 = jm_next_0(l_lineReader)
			_ = l_option
			if (jexc != 0) {
				break
			}
			jm_addOption_1__hS(this, l_option)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_addOption_1__hS(this, jr_literal(&jls_679348fd6db8, "Error"))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlSelect__m_setSelected_1__pS(this int64, p_selected int64) int64 {
	var l_selected int64 = p_selected
	_ = l_selected
	HtmlSelect__uset_selected(this, l_selected)
	return 0
	return 0
}
func HtmlSelect__m_isMultiple_0(this int64) int64 {
	return HtmlSelect__uget_isMultipleSelect(this)
	return 0
	return 0
}
func HtmlSelect__m_setMultiple_1__pZ(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	HtmlSelect__uset_isMultipleSelect(this, l_value)
	return 0
	return 0
}
func HtmlSelect__m_getOptions_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_optionsArray int64 = jm_toArray_0(HtmlSelect__uget_options(this))
	_ = l_optionsArray
	if (jexc != 0) {
		return 0
	}
	var l_optionsSize int64 = jr_alen(l_optionsArray)
	_ = l_optionsSize
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N70350 bool = true
		_ = jfirst_N70350
		for {
			if (!jfirst_N70350) {
				l_i = ji((l_i + 1))
			}
			jfirst_N70350 = false
			if (!jt(jb((l_i < l_optionsSize)))) {
				break
			}
			var l_value int64 = jr_aget(l_optionsArray, l_i)
			_ = l_value
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((l_value != 0))) && jt(jb((jm_compareTo_1__hS(l_value, jgetf_EMPTY_STRING(l_stringUtil)) != 0)))))) {
				l_result = jr_concat(l_result, HtmlSelect__uget_STARTOPTION(this))
				l_result = jr_concat(l_result, HtmlSelect__uget_END(this))
				l_result = jr_concat(l_result, l_value)
				l_result = jr_concat(l_result, HtmlSelect__uget_ENDOPTION(this))
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_result
	return 0
	return 0
}
func HtmlSelect__m_toString_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_result int64 = jgetf_EMPTY_STRING(l_stringUtil)
	_ = l_result
	var l_attributeKeys int64 = jm_toArray_0(jm_keySet_0(HtmlSelect__uget_otherAttributes(this)))
	_ = l_attributeKeys
	if (jexc != 0) {
		return 0
	}
	var l_attributeSize int64 = jr_alen(l_attributeKeys)
	_ = l_attributeSize
	l_result = HtmlSelect__uget_before(this)
	l_result = jr_concat(l_result, HtmlSelect__uget_STARTSELECT(this))
	l_result = jr_concat(l_result, HtmlSelect__uget_NAME(this))
	l_result = jr_concat(l_result, HtmlSelect__uget_name(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	l_result = jr_concat(l_result, HtmlSelect__uget_SIZE(this))
	l_result = jr_concat(l_result, HtmlSelect__uget_size(this))
	l_result = jr_concat(l_result, jr_literal(&jls_16c7651e5130, "\" "))
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N71111 bool = true
		_ = jfirst_N71111
		for {
			if (!jfirst_N71111) {
				l_i = ji((l_i + 1))
			}
			jfirst_N71111 = false
			if (!jt(jb((l_i < l_attributeSize)))) {
				break
			}
			var l_key int64 = jr_aget(l_attributeKeys, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(HtmlSelect__uget_otherAttributes(this), l_key)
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
	if jt(jm_isMultiple_0(this)) {
		l_result = jr_concat(l_result, jr_concat(jr_concat(jr_literal(&jls_fcc3d7489d15, " "), HtmlSelect__uget_multiple(this)), jr_literal(&jls_fcc3d7489d15, " ")))
	}
	l_result = jr_concat(l_result, HtmlSelect__uget_END(this))
	l_result = jr_concat(l_result, jr_strOf(jm_getOptions_0(this)))
	if (jexc != 0) {
		return 0
	}
	l_result = jr_concat(l_result, HtmlSelect__uget_ENDSELECT(this))
	l_result = jr_concat(l_result, HtmlSelect__uget_after(this))
	return l_result
	return 0
	return 0
}
var jls_536e5a433e1e int64 = 0
var jls_5c8174111f74 int64 = 0
var jls_5616db87e12f int64 = 0
var jls_dca0406d74a7 int64 = 0
var jls_7e05ecbfb78d int64 = 0
var jls_11e301185b8a int64 = 0
var jls_f335f9ef8db0 int64 = 0
var jls_7f003f06715f int64 = 0
var jls_a6881eece205 int64 = 0
var jls_679348fd6db8 int64 = 0
var jls_16c7651e5130 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_fcc3d7489d15 int64 = 0

