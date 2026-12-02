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
// jclass SpecialItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var SpecialItemsRequestHelperFactory__sinit int64 = 0
var SpecialItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func SpecialItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	SpecialItemsRequestHelperFactory__clinit()
	return SpecialItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func SpecialItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	SpecialItemsRequestHelperFactory__clinit()
	SpecialItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var SpecialItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func SpecialItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	SpecialItemsRequestHelperFactory__clinit()
	return SpecialItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func SpecialItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	SpecialItemsRequestHelperFactory__clinit()
	SpecialItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func SpecialItemsRequestHelperFactory__clinit() int64 {
	if (SpecialItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	SpecialItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	SpecialItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_1c59f53a881c, "admin.taghelpers.SpecialItemsRequestHelper")
	SpecialItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_10ae9f2f32b1, "SpecialItemsRequestHelperFactory")
	return 0
	return 0
}
func SpecialItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func SpecialItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SpecialItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func SpecialItemsRequestHelperFactory__new_0() int64 {
	SpecialItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_SpecialItemsRequestHelperFactory, jsize_SpecialItemsRequestHelperFactory)
	_ = this
	SpecialItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SpecialItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(SpecialItemsRequestHelperFactory__uget_FACTORYNAME(this), SpecialItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_1c59f53a881c int64 = 0
var jls_10ae9f2f32b1 int64 = 0

