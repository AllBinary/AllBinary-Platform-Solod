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
// jclass StoreFrontsHelperFactory extends Object implements TagHelperFactoryInterface
var StoreFrontsHelperFactory__sinit int64 = 0
var StoreFrontsHelperFactory__sv_CLASSNAME int64 = 0
func StoreFrontsHelperFactory__sget_CLASSNAME() int64 {
	StoreFrontsHelperFactory__clinit()
	return StoreFrontsHelperFactory__sv_CLASSNAME
	return 0
}
func StoreFrontsHelperFactory__sset_CLASSNAME(v int64) int64 {
	StoreFrontsHelperFactory__clinit()
	StoreFrontsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var StoreFrontsHelperFactory__sv_FACTORYNAME int64 = 0
func StoreFrontsHelperFactory__sget_FACTORYNAME() int64 {
	StoreFrontsHelperFactory__clinit()
	return StoreFrontsHelperFactory__sv_FACTORYNAME
	return 0
}
func StoreFrontsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	StoreFrontsHelperFactory__clinit()
	StoreFrontsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func StoreFrontsHelperFactory__clinit() int64 {
	if (StoreFrontsHelperFactory__sinit != 0) {
		return 0
	}
	StoreFrontsHelperFactory__sinit = 1
	Object__clinit()
	StoreFrontsHelperFactory__sv_CLASSNAME = jr_literal(&jls_fcd0d810e2b8, "admin.taghelpers.StoreFrontsHelper")
	StoreFrontsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_bfab2c00cf6d, "StoreFrontsHelperFactory")
	return 0
	return 0
}
func StoreFrontsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontsHelperFactory__initFields(this)
	return 0
	return 0
}
func StoreFrontsHelperFactory__new_0() int64 {
	StoreFrontsHelperFactory__clinit()
	var this int64 = jnew(jcid_StoreFrontsHelperFactory, jsize_StoreFrontsHelperFactory)
	_ = this
	StoreFrontsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(StoreFrontsHelperFactory__uget_FACTORYNAME(this), StoreFrontsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_fcd0d810e2b8 int64 = 0
var jls_bfab2c00cf6d int64 = 0

