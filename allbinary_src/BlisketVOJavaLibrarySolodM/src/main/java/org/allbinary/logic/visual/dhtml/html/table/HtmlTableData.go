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
// jclass HtmlTableData extends Object
// jfield HtmlTableData LEFT RIGHT NONE TOP BOTTOM TOPBOT SIDES ALL BORDERED BASIC ROWS FRAMES
var HtmlTableData__sinit int64 = 0
var HtmlTableData__sv_instance int64 = 0
func HtmlTableData__sget_instance() int64 {
	HtmlTableData__clinit()
	return HtmlTableData__sv_instance
	return 0
}
func HtmlTableData__sset_instance(v int64) int64 {
	HtmlTableData__clinit()
	HtmlTableData__sv_instance = v
	return v
	return 0
}
func HtmlTableData__clinit() int64 {
	if (HtmlTableData__sinit != 0) {
		return 0
	}
	HtmlTableData__sinit = 1
	Object__clinit()
	HtmlTableData__sv_instance = HtmlTableData__new_0()
	return 0
	return 0
}
func HtmlTableData__initFields(this int64) int64 {
	HtmlTableData__uset_LEFT(this, jgetf_LEFT(CommonStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_RIGHT(this, jgetf_RIGHT(CommonStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_NONE(this, jr_literal(&jls_f6d62a8e6920, "none"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_TOP(this, jr_literal(&jls_b8176b3c9110, "top"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_BOTTOM(this, jr_literal(&jls_39c543e1ea10, "bottom"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_TOPBOT(this, jr_literal(&jls_9e8d4303c2f6, "topbot"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_SIDES(this, jr_literal(&jls_3027ae360a9c, "sides"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_ALL(this, jr_literal(&jls_cc42010ec8e7, "all"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_BORDERED(this, jr_literal(&jls_1bfb06a76066, "border"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_BASIC(this, jr_literal(&jls_6f41a7a3f12c, "basic"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_ROWS(this, jr_literal(&jls_2853c202236e, "rows"))
	if (jexc != 0) {
		return 0
	}
	HtmlTableData__uset_FRAMES(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(7), 0, HtmlTableData__uget_NONE(this)), 1, HtmlTableData__uget_TOP(this)), 2, HtmlTableData__uget_BOTTOM(this)), 3, HtmlTableData__uget_TOPBOT(this)), 4, HtmlTableData__uget_SIDES(this)), 5, HtmlTableData__uget_ALL(this)), 6, HtmlTableData__uget_BORDERED(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTableData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return HtmlTableData__initFields(this)
	return 0
}
func HtmlTableData__new_0() int64 {
	HtmlTableData__clinit()
	var this int64 = jnew(jcid_HtmlTableData, jsize_HtmlTableData)
	_ = this
	HtmlTableData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlTableData__s_getInstance_0() int64 {
	HtmlTableData__clinit()
	return HtmlTableData__sget_instance()
	return 0
	return 0
}
var jls_f6d62a8e6920 int64 = 0
var jls_b8176b3c9110 int64 = 0
var jls_39c543e1ea10 int64 = 0
var jls_9e8d4303c2f6 int64 = 0
var jls_3027ae360a9c int64 = 0
var jls_cc42010ec8e7 int64 = 0
var jls_1bfb06a76066 int64 = 0
var jls_6f41a7a3f12c int64 = 0
var jls_2853c202236e int64 = 0

