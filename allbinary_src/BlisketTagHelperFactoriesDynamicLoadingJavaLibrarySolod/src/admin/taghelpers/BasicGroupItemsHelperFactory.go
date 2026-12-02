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
// jclass BasicGroupItemsHelperFactory extends Object implements TagHelperFactoryInterface
var BasicGroupItemsHelperFactory__sinit int64 = 0
var BasicGroupItemsHelperFactory__sv_CLASSNAME int64 = 0
func BasicGroupItemsHelperFactory__sget_CLASSNAME() int64 {
	BasicGroupItemsHelperFactory__clinit()
	return BasicGroupItemsHelperFactory__sv_CLASSNAME
	return 0
}
func BasicGroupItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasicGroupItemsHelperFactory__clinit()
	BasicGroupItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasicGroupItemsHelperFactory__sv_FACTORYNAME int64 = 0
func BasicGroupItemsHelperFactory__sget_FACTORYNAME() int64 {
	BasicGroupItemsHelperFactory__clinit()
	return BasicGroupItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func BasicGroupItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasicGroupItemsHelperFactory__clinit()
	BasicGroupItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasicGroupItemsHelperFactory__clinit() int64 {
	if (BasicGroupItemsHelperFactory__sinit != 0) {
		return 0
	}
	BasicGroupItemsHelperFactory__sinit = 1
	Object__clinit()
	BasicGroupItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_cc5b4e453486, "admin.taghelpers.BasicGroupItemsHelper")
	BasicGroupItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_ff89de19f969, "BasicGroupItemsHelperFactory")
	return 0
	return 0
}
func BasicGroupItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicGroupItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicGroupItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func BasicGroupItemsHelperFactory__new_0() int64 {
	BasicGroupItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_BasicGroupItemsHelperFactory, jsize_BasicGroupItemsHelperFactory)
	_ = this
	BasicGroupItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicGroupItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasicGroupItemsHelperFactory__uget_FACTORYNAME(this), BasicGroupItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_cc5b4e453486 int64 = 0
var jls_ff89de19f969 int64 = 0

