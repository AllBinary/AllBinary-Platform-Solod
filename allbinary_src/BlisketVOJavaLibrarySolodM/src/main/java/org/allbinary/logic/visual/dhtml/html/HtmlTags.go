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
// jclass HtmlTags extends Object
// jfield HtmlTags htmlTagVector
var HtmlTags__sinit int64 = 0
func HtmlTags__clinit() int64 {
	if (HtmlTags__sinit != 0) {
		return 0
	}
	HtmlTags__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func HtmlTags__initFields(this int64) int64 {
	return 0
	return 0
}
func HtmlTags__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HtmlTags__initFields(this)
	HtmlTags__uset_htmlTagVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTags__new_0() int64 {
	HtmlTags__clinit()
	var this int64 = jnew(jcid_HtmlTags, jsize_HtmlTags)
	_ = this
	HtmlTags__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HtmlTags__m_get_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	return jm_get_1__hI(HtmlTags__uget_htmlTagVector(this), l_index)
	return 0
	return 0
}
func HtmlTags__m_add_1__pO(this int64, p_htmlTag int64) int64 {
	var l_htmlTag int64 = p_htmlTag
	_ = l_htmlTag
	jm_add_1__hO(HtmlTags__uget_htmlTagVector(this), l_htmlTag)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HtmlTags__m_size_0(this int64) int64 {
	return jm_size_0(HtmlTags__uget_htmlTagVector(this))
	return 0
	return 0
}

