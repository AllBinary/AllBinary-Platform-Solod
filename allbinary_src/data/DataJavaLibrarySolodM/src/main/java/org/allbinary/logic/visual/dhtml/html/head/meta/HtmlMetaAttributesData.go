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
// jclass HtmlMetaAttributesData extends Object
// jfield HtmlMetaAttributesData NAME_VALUE HTTP_EQUIV_VALUE
var HtmlMetaAttributesData__sinit int64 = 0
var HtmlMetaAttributesData__sv_instance int64 = 0
func HtmlMetaAttributesData__sget_instance() int64 {
	HtmlMetaAttributesData__clinit()
	return HtmlMetaAttributesData__sv_instance
	return 0
}
func HtmlMetaAttributesData__sset_instance(v int64) int64 {
	HtmlMetaAttributesData__clinit()
	HtmlMetaAttributesData__sv_instance = v
	return v
	return 0
}
func HtmlMetaAttributesData__clinit() int64 {
	if (HtmlMetaAttributesData__sinit != 0) {
		return 0
	}
	HtmlMetaAttributesData__sinit = 1
	Object__clinit()
	HtmlMetaAttributesData__sv_instance = HtmlMetaAttributesData__new_0()
	return 0
	return 0
}
func HtmlMetaAttributesData__initFields(this int64) int64 {
	HtmlMetaAttributesData__uset_NAME_VALUE(this, jr_literal(&jls_984fecde60a1, "name"))
	if (jexc != 0) {
		return 0
	}
	HtmlMetaAttributesData__uset_HTTP_EQUIV_VALUE(this, jr_literal(&jls_9ca024e9f2d8, "http-equiv"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlMetaAttributesData__s_getInstance_0() int64 {
	HtmlMetaAttributesData__clinit()
	return HtmlMetaAttributesData__sget_instance()
	return 0
	return 0
}
func HtmlMetaAttributesData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlMetaAttributesData__initFields(this)
	return 0
	return 0
}
func HtmlMetaAttributesData__new_0() int64 {
	HtmlMetaAttributesData__clinit()
	var this int64 = jnew(jcid_HtmlMetaAttributesData, jsize_HtmlMetaAttributesData)
	_ = this
	HtmlMetaAttributesData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_984fecde60a1 int64 = 0
var jls_9ca024e9f2d8 int64 = 0

