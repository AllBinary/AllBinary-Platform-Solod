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
// jclass StoreFrontHelperFactory extends Object implements TagHelperFactoryInterface
var StoreFrontHelperFactory__sinit int64 = 0
var StoreFrontHelperFactory__sv_CLASSNAME int64 = 0
func StoreFrontHelperFactory__sget_CLASSNAME() int64 {
	StoreFrontHelperFactory__clinit()
	return StoreFrontHelperFactory__sv_CLASSNAME
	return 0
}
func StoreFrontHelperFactory__sset_CLASSNAME(v int64) int64 {
	StoreFrontHelperFactory__clinit()
	StoreFrontHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var StoreFrontHelperFactory__sv_FACTORYNAME int64 = 0
func StoreFrontHelperFactory__sget_FACTORYNAME() int64 {
	StoreFrontHelperFactory__clinit()
	return StoreFrontHelperFactory__sv_FACTORYNAME
	return 0
}
func StoreFrontHelperFactory__sset_FACTORYNAME(v int64) int64 {
	StoreFrontHelperFactory__clinit()
	StoreFrontHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func StoreFrontHelperFactory__clinit() int64 {
	if (StoreFrontHelperFactory__sinit != 0) {
		return 0
	}
	StoreFrontHelperFactory__sinit = 1
	Object__clinit()
	StoreFrontHelperFactory__sv_CLASSNAME = jr_literal(&jls_9ee458ef45dc, "admin.taghelpers.StoreFrontHelper")
	StoreFrontHelperFactory__sv_FACTORYNAME = jr_literal(&jls_5f26146b78fa, "StoreFrontHelperFactory")
	return 0
	return 0
}
func StoreFrontHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontHelperFactory__initFields(this)
	return 0
	return 0
}
func StoreFrontHelperFactory__new_0() int64 {
	StoreFrontHelperFactory__clinit()
	var this int64 = jnew(jcid_StoreFrontHelperFactory, jsize_StoreFrontHelperFactory)
	_ = this
	StoreFrontHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(StoreFrontHelperFactory__uget_FACTORYNAME(this), StoreFrontHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_9ee458ef45dc int64 = 0
var jls_5f26146b78fa int64 = 0

