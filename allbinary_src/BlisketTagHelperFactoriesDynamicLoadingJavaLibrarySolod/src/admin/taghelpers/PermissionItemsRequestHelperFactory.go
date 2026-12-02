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
// jclass PermissionItemsRequestHelperFactory extends Object implements TagHelperFactoryInterface
var PermissionItemsRequestHelperFactory__sinit int64 = 0
var PermissionItemsRequestHelperFactory__sv_CLASSNAME int64 = 0
func PermissionItemsRequestHelperFactory__sget_CLASSNAME() int64 {
	PermissionItemsRequestHelperFactory__clinit()
	return PermissionItemsRequestHelperFactory__sv_CLASSNAME
	return 0
}
func PermissionItemsRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	PermissionItemsRequestHelperFactory__clinit()
	PermissionItemsRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PermissionItemsRequestHelperFactory__sv_FACTORYNAME int64 = 0
func PermissionItemsRequestHelperFactory__sget_FACTORYNAME() int64 {
	PermissionItemsRequestHelperFactory__clinit()
	return PermissionItemsRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func PermissionItemsRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PermissionItemsRequestHelperFactory__clinit()
	PermissionItemsRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PermissionItemsRequestHelperFactory__clinit() int64 {
	if (PermissionItemsRequestHelperFactory__sinit != 0) {
		return 0
	}
	PermissionItemsRequestHelperFactory__sinit = 1
	Object__clinit()
	PermissionItemsRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_a28f95a7a8b4, "admin.taghelpers.PermissionItemsRequestHelper")
	PermissionItemsRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1a795588d8f5, "PermissionItemsRequestHelperFactory")
	return 0
	return 0
}
func PermissionItemsRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PermissionItemsRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PermissionItemsRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func PermissionItemsRequestHelperFactory__new_0() int64 {
	PermissionItemsRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_PermissionItemsRequestHelperFactory, jsize_PermissionItemsRequestHelperFactory)
	_ = this
	PermissionItemsRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PermissionItemsRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PermissionItemsRequestHelperFactory__uget_FACTORYNAME(this), PermissionItemsRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_a28f95a7a8b4 int64 = 0
var jls_1a795588d8f5 int64 = 0

