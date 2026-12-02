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
// jclass XmlOptionItemsHelperFactory extends Object implements TagHelperFactoryInterface
var XmlOptionItemsHelperFactory__sinit int64 = 0
var XmlOptionItemsHelperFactory__sv_CLASSNAME int64 = 0
func XmlOptionItemsHelperFactory__sget_CLASSNAME() int64 {
	XmlOptionItemsHelperFactory__clinit()
	return XmlOptionItemsHelperFactory__sv_CLASSNAME
	return 0
}
func XmlOptionItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	XmlOptionItemsHelperFactory__clinit()
	XmlOptionItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var XmlOptionItemsHelperFactory__sv_FACTORYNAME int64 = 0
func XmlOptionItemsHelperFactory__sget_FACTORYNAME() int64 {
	XmlOptionItemsHelperFactory__clinit()
	return XmlOptionItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func XmlOptionItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	XmlOptionItemsHelperFactory__clinit()
	XmlOptionItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func XmlOptionItemsHelperFactory__clinit() int64 {
	if (XmlOptionItemsHelperFactory__sinit != 0) {
		return 0
	}
	XmlOptionItemsHelperFactory__sinit = 1
	Object__clinit()
	XmlOptionItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_77d91919e844, "admin.taghelpers.XmlOptionItemsHelper")
	XmlOptionItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_361c82a5a324, "XmlOptionHelperFactory")
	return 0
	return 0
}
func XmlOptionItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func XmlOptionItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XmlOptionItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func XmlOptionItemsHelperFactory__new_0() int64 {
	XmlOptionItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_XmlOptionItemsHelperFactory, jsize_XmlOptionItemsHelperFactory)
	_ = this
	XmlOptionItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlOptionItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(XmlOptionItemsHelperFactory__uget_FACTORYNAME(this), XmlOptionItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_77d91919e844 int64 = 0
var jls_361c82a5a324 int64 = 0

