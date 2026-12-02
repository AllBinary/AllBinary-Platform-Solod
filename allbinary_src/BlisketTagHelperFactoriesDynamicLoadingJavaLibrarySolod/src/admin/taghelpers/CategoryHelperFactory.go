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
// jclass CategoryHelperFactory extends Object implements TagHelperFactoryInterface
var CategoryHelperFactory__sinit int64 = 0
var CategoryHelperFactory__sv_CLASSNAME int64 = 0
func CategoryHelperFactory__sget_CLASSNAME() int64 {
	CategoryHelperFactory__clinit()
	return CategoryHelperFactory__sv_CLASSNAME
	return 0
}
func CategoryHelperFactory__sset_CLASSNAME(v int64) int64 {
	CategoryHelperFactory__clinit()
	CategoryHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var CategoryHelperFactory__sv_FACTORYNAME int64 = 0
func CategoryHelperFactory__sget_FACTORYNAME() int64 {
	CategoryHelperFactory__clinit()
	return CategoryHelperFactory__sv_FACTORYNAME
	return 0
}
func CategoryHelperFactory__sset_FACTORYNAME(v int64) int64 {
	CategoryHelperFactory__clinit()
	CategoryHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func CategoryHelperFactory__clinit() int64 {
	if (CategoryHelperFactory__sinit != 0) {
		return 0
	}
	CategoryHelperFactory__sinit = 1
	Object__clinit()
	CategoryHelperFactory__sv_CLASSNAME = jr_literal(&jls_2ce8334898c0, "admin.taghelpers.CategoryHelper")
	CategoryHelperFactory__sv_FACTORYNAME = jr_literal(&jls_12cfb2040f66, "CategoryHelperFactory")
	return 0
	return 0
}
func CategoryHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CategoryHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryHelperFactory__initFields(this)
	return 0
	return 0
}
func CategoryHelperFactory__new_0() int64 {
	CategoryHelperFactory__clinit()
	var this int64 = jnew(jcid_CategoryHelperFactory, jsize_CategoryHelperFactory)
	_ = this
	CategoryHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(CategoryHelperFactory__uget_FACTORYNAME(this), CategoryHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_2ce8334898c0 int64 = 0
var jls_12cfb2040f66 int64 = 0

