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
// jclass CategoryRequestHelperFactory extends Object implements TagHelperFactoryInterface
var CategoryRequestHelperFactory__sinit int64 = 0
var CategoryRequestHelperFactory__sv_CLASSNAME int64 = 0
func CategoryRequestHelperFactory__sget_CLASSNAME() int64 {
	CategoryRequestHelperFactory__clinit()
	return CategoryRequestHelperFactory__sv_CLASSNAME
	return 0
}
func CategoryRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	CategoryRequestHelperFactory__clinit()
	CategoryRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var CategoryRequestHelperFactory__sv_FACTORYNAME int64 = 0
func CategoryRequestHelperFactory__sget_FACTORYNAME() int64 {
	CategoryRequestHelperFactory__clinit()
	return CategoryRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func CategoryRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	CategoryRequestHelperFactory__clinit()
	CategoryRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func CategoryRequestHelperFactory__clinit() int64 {
	if (CategoryRequestHelperFactory__sinit != 0) {
		return 0
	}
	CategoryRequestHelperFactory__sinit = 1
	Object__clinit()
	CategoryRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_ec62893c6344, "admin.taghelpers.CategoryRequestHelper")
	CategoryRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_7407c2a9ebd7, "CategoryRequestHelperFactory")
	return 0
	return 0
}
func CategoryRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CategoryRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func CategoryRequestHelperFactory__new_0() int64 {
	CategoryRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_CategoryRequestHelperFactory, jsize_CategoryRequestHelperFactory)
	_ = this
	CategoryRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(CategoryRequestHelperFactory__uget_FACTORYNAME(this), CategoryRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_ec62893c6344 int64 = 0
var jls_7407c2a9ebd7 int64 = 0

