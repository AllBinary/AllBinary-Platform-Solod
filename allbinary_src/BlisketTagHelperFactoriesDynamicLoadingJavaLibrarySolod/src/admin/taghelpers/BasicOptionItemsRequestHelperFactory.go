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
// jclass BasicOptionItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var BasicOptionItemsRequestHelperFactory__sinit int64 = 0
var BasicOptionItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func BasicOptionItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	BasicOptionItemsRequestHelperFactory__clinit()
	return BasicOptionItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func BasicOptionItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasicOptionItemsRequestHelperFactory__clinit()
	BasicOptionItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasicOptionItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func BasicOptionItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	BasicOptionItemsRequestHelperFactory__clinit()
	return BasicOptionItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func BasicOptionItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasicOptionItemsRequestHelperFactory__clinit()
	BasicOptionItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasicOptionItemsRequestHelperFactory__clinit() int64 {
	if (BasicOptionItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	BasicOptionItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	BasicOptionItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_391b6d9db7e6, "admin.taghelpers.BasicOptionItemsRequestHelper")
	BasicOptionItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_bec274bce234, "BasicOptionItemsRequestHelperFactory")
	return 0
	return 0
}
func BasicOptionItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicOptionItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicOptionItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func BasicOptionItemsRequestHelperFactory__new_0() int64 {
	BasicOptionItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_BasicOptionItemsRequestHelperFactory, jsize_BasicOptionItemsRequestHelperFactory)
	_ = this
	BasicOptionItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicOptionItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasicOptionItemsRequestHelperFactory__uget_FACTORYNAME(this), BasicOptionItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_391b6d9db7e6 int64 = 0
var jls_bec274bce234 int64 = 0

