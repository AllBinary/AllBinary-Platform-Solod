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
// jclass CustomItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var CustomItemsRequestHelperFactory__sinit int64 = 0
var CustomItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func CustomItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	CustomItemsRequestHelperFactory__clinit()
	return CustomItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func CustomItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	CustomItemsRequestHelperFactory__clinit()
	CustomItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var CustomItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func CustomItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	CustomItemsRequestHelperFactory__clinit()
	return CustomItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func CustomItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	CustomItemsRequestHelperFactory__clinit()
	CustomItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func CustomItemsRequestHelperFactory__clinit() int64 {
	if (CustomItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	CustomItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	CustomItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_2726ea3dca9f, "admin.taghelpers.CustomItemsRequestHelper")
	CustomItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_69794834da6a, "CustomItemsRequestHelperFactory")
	return 0
	return 0
}
func CustomItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CustomItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func CustomItemsRequestHelperFactory__new_0() int64 {
	CustomItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_CustomItemsRequestHelperFactory, jsize_CustomItemsRequestHelperFactory)
	_ = this
	CustomItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(CustomItemsRequestHelperFactory__uget_FACTORYNAME(this), CustomItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_2726ea3dca9f int64 = 0
var jls_69794834da6a int64 = 0

