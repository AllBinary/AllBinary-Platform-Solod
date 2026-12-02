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
// jclass HtmlInputData extends Object
// jfield HtmlInputData TEXT RADIO CHECKBOX HIDDEN IMAGE PASSWORD RESET SUBMIT TYPES
var HtmlInputData__sinit int64 = 0
var HtmlInputData__sv_instance int64 = 0
func HtmlInputData__sget_instance() int64 {
	HtmlInputData__clinit()
	return HtmlInputData__sv_instance
	return 0
}
func HtmlInputData__sset_instance(v int64) int64 {
	HtmlInputData__clinit()
	HtmlInputData__sv_instance = v
	return v
	return 0
}
func HtmlInputData__clinit() int64 {
	if (HtmlInputData__sinit != 0) {
		return 0
	}
	HtmlInputData__sinit = 1
	Object__clinit()
	HtmlInputData__sv_instance = HtmlInputData__new_0()
	return 0
	return 0
}
func HtmlInputData__initFields(this int64) int64 {
	HtmlInputData__uset_TEXT(this, jr_literal(&jls_20cd815523e5, "text"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_RADIO(this, jr_literal(&jls_f8b413176aa6, "radio"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_CHECKBOX(this, jr_literal(&jls_7b5569069708, "checkbox"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_HIDDEN(this, jr_literal(&jls_11ebc7c8568e, "hidden"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_IMAGE(this, jr_literal(&jls_db8857fe56c1, "image"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_PASSWORD(this, jr_literal(&jls_d67d52e1de77, "password"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_RESET(this, jr_literal(&jls_3e4dfee239b1, "reset"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_SUBMIT(this, jr_literal(&jls_96d38ad15fb1, "submit"))
	if (jexc != 0) {
		return 0
	}
	HtmlInputData__uset_TYPES(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(9), 0, HtmlInputData__uget_TEXT(this)), 1, HtmlInputData__uget_RADIO(this)), 2, HtmlInputData__uget_CHECKBOX(this)), 3, HtmlInputData__uget_HIDDEN(this)), 4, HtmlInputData__uget_IMAGE(this)), 5, HtmlInputData__uget_PASSWORD(this)), 6, HtmlInputData__uget_RADIO(this)), 7, HtmlInputData__uget_RESET(this)), 8, HtmlInputData__uget_SUBMIT(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlInputData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return HtmlInputData__initFields(this)
	return 0
}
func HtmlInputData__new_0() int64 {
	HtmlInputData__clinit()
	var this int64 = jnew(jcid_HtmlInputData, jsize_HtmlInputData)
	_ = this
	HtmlInputData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlInputData__s_getInstance_0() int64 {
	HtmlInputData__clinit()
	return HtmlInputData__sget_instance()
	return 0
	return 0
}
var jls_20cd815523e5 int64 = 0
var jls_f8b413176aa6 int64 = 0
var jls_7b5569069708 int64 = 0
var jls_11ebc7c8568e int64 = 0
var jls_db8857fe56c1 int64 = 0
var jls_d67d52e1de77 int64 = 0
var jls_3e4dfee239b1 int64 = 0
var jls_96d38ad15fb1 int64 = 0

