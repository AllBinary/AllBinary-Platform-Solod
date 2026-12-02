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
// jpackage admin.taghelpers
// jclass XmlOptionItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var XmlOptionItemsRequestHelperFactory__sinit int64 = 0
var XmlOptionItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func XmlOptionItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	XmlOptionItemsRequestHelperFactory__clinit()
	return XmlOptionItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func XmlOptionItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	XmlOptionItemsRequestHelperFactory__clinit()
	XmlOptionItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var XmlOptionItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func XmlOptionItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	XmlOptionItemsRequestHelperFactory__clinit()
	return XmlOptionItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func XmlOptionItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	XmlOptionItemsRequestHelperFactory__clinit()
	XmlOptionItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func XmlOptionItemsRequestHelperFactory__clinit() int64 {
	if (XmlOptionItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	XmlOptionItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	XmlOptionItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_1c33725584cc, "admin.taghelpers.XmlOptionItemsRequestHelper")
	XmlOptionItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_361c82a5a324, "XmlOptionHelperFactory")
	return 0
	return 0
}
func XmlOptionItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func XmlOptionItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XmlOptionItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func XmlOptionItemsRequestHelperFactory__new_0() int64 {
	XmlOptionItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_XmlOptionItemsRequestHelperFactory, jsize_XmlOptionItemsRequestHelperFactory)
	_ = this
	XmlOptionItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlOptionItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(XmlOptionItemsRequestHelperFactory__uget_FACTORYNAME(this), XmlOptionItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_1c33725584cc int64 = 0
var jls_361c82a5a324 int64 = 0

