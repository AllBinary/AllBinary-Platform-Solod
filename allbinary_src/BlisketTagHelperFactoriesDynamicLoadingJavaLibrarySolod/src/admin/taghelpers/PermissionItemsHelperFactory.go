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
// jclass PermissionItemsHelperFactory extends Object implements TagHelperFactoryInterface
var PermissionItemsHelperFactory__sinit int64 = 0
var PermissionItemsHelperFactory__sv_CLASSNAME int64 = 0
func PermissionItemsHelperFactory__sget_CLASSNAME() int64 {
	PermissionItemsHelperFactory__clinit()
	return PermissionItemsHelperFactory__sv_CLASSNAME
	return 0
}
func PermissionItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	PermissionItemsHelperFactory__clinit()
	PermissionItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PermissionItemsHelperFactory__sv_FACTORYNAME int64 = 0
func PermissionItemsHelperFactory__sget_FACTORYNAME() int64 {
	PermissionItemsHelperFactory__clinit()
	return PermissionItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func PermissionItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PermissionItemsHelperFactory__clinit()
	PermissionItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PermissionItemsHelperFactory__clinit() int64 {
	if (PermissionItemsHelperFactory__sinit != 0) {
		return 0
	}
	PermissionItemsHelperFactory__sinit = 1
	Object__clinit()
	PermissionItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_3721889ed570, "admin.taghelpers.PermissionItemsHelper")
	PermissionItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_61d83c62a107, "PermissionItemsHelperFactory")
	return 0
	return 0
}
func PermissionItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PermissionItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PermissionItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func PermissionItemsHelperFactory__new_0() int64 {
	PermissionItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_PermissionItemsHelperFactory, jsize_PermissionItemsHelperFactory)
	_ = this
	PermissionItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PermissionItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PermissionItemsHelperFactory__uget_FACTORYNAME(this), PermissionItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_3721889ed570 int64 = 0
var jls_61d83c62a107 int64 = 0

