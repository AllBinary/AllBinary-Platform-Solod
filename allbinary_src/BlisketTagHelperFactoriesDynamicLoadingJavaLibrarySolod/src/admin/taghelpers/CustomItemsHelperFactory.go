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
// jclass CustomItemsHelperFactory extends Object implements TagHelperFactoryInterface
var CustomItemsHelperFactory__sinit int64 = 0
var CustomItemsHelperFactory__sv_CLASSNAME int64 = 0
func CustomItemsHelperFactory__sget_CLASSNAME() int64 {
	CustomItemsHelperFactory__clinit()
	return CustomItemsHelperFactory__sv_CLASSNAME
	return 0
}
func CustomItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	CustomItemsHelperFactory__clinit()
	CustomItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var CustomItemsHelperFactory__sv_FACTORYNAME int64 = 0
func CustomItemsHelperFactory__sget_FACTORYNAME() int64 {
	CustomItemsHelperFactory__clinit()
	return CustomItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func CustomItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	CustomItemsHelperFactory__clinit()
	CustomItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func CustomItemsHelperFactory__clinit() int64 {
	if (CustomItemsHelperFactory__sinit != 0) {
		return 0
	}
	CustomItemsHelperFactory__sinit = 1
	Object__clinit()
	CustomItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_6861142a3d79, "admin.taghelpers.CustomItemsHelper")
	CustomItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_bd9a4431e21e, "CustomItemselperFactory")
	return 0
	return 0
}
func CustomItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CustomItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func CustomItemsHelperFactory__new_0() int64 {
	CustomItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_CustomItemsHelperFactory, jsize_CustomItemsHelperFactory)
	_ = this
	CustomItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(CustomItemsHelperFactory__uget_FACTORYNAME(this), CustomItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_6861142a3d79 int64 = 0
var jls_bd9a4431e21e int64 = 0

