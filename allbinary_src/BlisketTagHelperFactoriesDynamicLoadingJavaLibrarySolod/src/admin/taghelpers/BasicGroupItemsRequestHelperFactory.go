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
// jclass BasicGroupItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var BasicGroupItemsRequestHelperFactory__sinit int64 = 0
var BasicGroupItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func BasicGroupItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	BasicGroupItemsRequestHelperFactory__clinit()
	return BasicGroupItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func BasicGroupItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasicGroupItemsRequestHelperFactory__clinit()
	BasicGroupItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasicGroupItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func BasicGroupItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	BasicGroupItemsRequestHelperFactory__clinit()
	return BasicGroupItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func BasicGroupItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasicGroupItemsRequestHelperFactory__clinit()
	BasicGroupItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasicGroupItemsRequestHelperFactory__clinit() int64 {
	if (BasicGroupItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	BasicGroupItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	BasicGroupItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_4f8a152c15d8, "admin.taghelpers.BasicGroupItemsRequestHelper")
	BasicGroupItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_a25ae0ce805e, "BasicGroupItemsRequestHelperFactory")
	return 0
	return 0
}
func BasicGroupItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicGroupItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicGroupItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func BasicGroupItemsRequestHelperFactory__new_0() int64 {
	BasicGroupItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_BasicGroupItemsRequestHelperFactory, jsize_BasicGroupItemsRequestHelperFactory)
	_ = this
	BasicGroupItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicGroupItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasicGroupItemsRequestHelperFactory__uget_FACTORYNAME(this), BasicGroupItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_4f8a152c15d8 int64 = 0
var jls_a25ae0ce805e int64 = 0

