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
// jpackage org.allbinary.logic.visual.dhtml.html.head.meta
// jclass HtmlMetaData extends Object
// jfield HtmlMetaData NAME LABEL VALUE
var HtmlMetaData__sinit int64 = 0
var HtmlMetaData__sv_instance int64 = 0
func HtmlMetaData__sget_instance() int64 {
	HtmlMetaData__clinit()
	return HtmlMetaData__sv_instance
	return 0
}
func HtmlMetaData__sset_instance(v int64) int64 {
	HtmlMetaData__clinit()
	HtmlMetaData__sv_instance = v
	return v
	return 0
}
func HtmlMetaData__clinit() int64 {
	if (HtmlMetaData__sinit != 0) {
		return 0
	}
	HtmlMetaData__sinit = 1
	Object__clinit()
	HtmlMetaData__sv_instance = HtmlMetaData__new_0()
	return 0
	return 0
}
func HtmlMetaData__initFields(this int64) int64 {
	HtmlMetaData__uset_NAME(this, jr_literal(&jls_526b946a6f1a, "HTMLMETA_NAME"))
	if (jexc != 0) {
		return 0
	}
	HtmlMetaData__uset_LABEL(this, jr_literal(&jls_868c2f36cb84, "HTMLMETA_LABEL"))
	if (jexc != 0) {
		return 0
	}
	HtmlMetaData__uset_VALUE(this, jr_literal(&jls_e975718c9f7d, "meta"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlMetaData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlMetaData__initFields(this)
	return 0
	return 0
}
func HtmlMetaData__new_0() int64 {
	HtmlMetaData__clinit()
	var this int64 = jnew(jcid_HtmlMetaData, jsize_HtmlMetaData)
	_ = this
	HtmlMetaData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlMetaData__s_getInstance_0() int64 {
	HtmlMetaData__clinit()
	return HtmlMetaData__sget_instance()
	return 0
	return 0
}
var jls_526b946a6f1a int64 = 0
var jls_868c2f36cb84 int64 = 0
var jls_e975718c9f7d int64 = 0

