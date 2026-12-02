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
// jclass BasicOptionItemsHelperFactory extends Object implements TagHelperFactoryInterface
var BasicOptionItemsHelperFactory__sinit int64 = 0
var BasicOptionItemsHelperFactory__sv_CLASSNAME int64 = 0
func BasicOptionItemsHelperFactory__sget_CLASSNAME() int64 {
	BasicOptionItemsHelperFactory__clinit()
	return BasicOptionItemsHelperFactory__sv_CLASSNAME
	return 0
}
func BasicOptionItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasicOptionItemsHelperFactory__clinit()
	BasicOptionItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasicOptionItemsHelperFactory__sv_FACTORYNAME int64 = 0
func BasicOptionItemsHelperFactory__sget_FACTORYNAME() int64 {
	BasicOptionItemsHelperFactory__clinit()
	return BasicOptionItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func BasicOptionItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasicOptionItemsHelperFactory__clinit()
	BasicOptionItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasicOptionItemsHelperFactory__clinit() int64 {
	if (BasicOptionItemsHelperFactory__sinit != 0) {
		return 0
	}
	BasicOptionItemsHelperFactory__sinit = 1
	Object__clinit()
	BasicOptionItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_79dd82ff68df, "admin.taghelpers.BasicOptionItemsHelper")
	BasicOptionItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_d744843f37e4, "BasicOptionItemsHelperFactory")
	return 0
	return 0
}
func BasicOptionItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicOptionItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicOptionItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func BasicOptionItemsHelperFactory__new_0() int64 {
	BasicOptionItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_BasicOptionItemsHelperFactory, jsize_BasicOptionItemsHelperFactory)
	_ = this
	BasicOptionItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicOptionItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasicOptionItemsHelperFactory__uget_FACTORYNAME(this), BasicOptionItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_79dd82ff68df int64 = 0
var jls_d744843f37e4 int64 = 0

