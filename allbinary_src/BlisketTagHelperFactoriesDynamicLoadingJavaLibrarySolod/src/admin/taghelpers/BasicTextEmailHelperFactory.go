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
// jclass BasicTextEmailHelperFactory extends Object implements TagHelperFactoryInterface
var BasicTextEmailHelperFactory__sinit int64 = 0
var BasicTextEmailHelperFactory__sv_CLASSNAME int64 = 0
func BasicTextEmailHelperFactory__sget_CLASSNAME() int64 {
	BasicTextEmailHelperFactory__clinit()
	return BasicTextEmailHelperFactory__sv_CLASSNAME
	return 0
}
func BasicTextEmailHelperFactory__sset_CLASSNAME(v int64) int64 {
	BasicTextEmailHelperFactory__clinit()
	BasicTextEmailHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var BasicTextEmailHelperFactory__sv_FACTORYNAME int64 = 0
func BasicTextEmailHelperFactory__sget_FACTORYNAME() int64 {
	BasicTextEmailHelperFactory__clinit()
	return BasicTextEmailHelperFactory__sv_FACTORYNAME
	return 0
}
func BasicTextEmailHelperFactory__sset_FACTORYNAME(v int64) int64 {
	BasicTextEmailHelperFactory__clinit()
	BasicTextEmailHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func BasicTextEmailHelperFactory__clinit() int64 {
	if (BasicTextEmailHelperFactory__sinit != 0) {
		return 0
	}
	BasicTextEmailHelperFactory__sinit = 1
	Object__clinit()
	BasicTextEmailHelperFactory__sv_CLASSNAME = jr_literal(&jls_b5b459eaee98, "admin.taghelpers.BasicTextEmailHelper")
	BasicTextEmailHelperFactory__sv_FACTORYNAME = jr_literal(&jls_e421a815f728, "BasicTextEmailHelperFactory")
	return 0
	return 0
}
func BasicTextEmailHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicTextEmailHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicTextEmailHelperFactory__initFields(this)
	return 0
	return 0
}
func BasicTextEmailHelperFactory__new_0() int64 {
	BasicTextEmailHelperFactory__clinit()
	var this int64 = jnew(jcid_BasicTextEmailHelperFactory, jsize_BasicTextEmailHelperFactory)
	_ = this
	BasicTextEmailHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicTextEmailHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(BasicTextEmailHelperFactory__uget_FACTORYNAME(this), BasicTextEmailHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_b5b459eaee98 int64 = 0
var jls_e421a815f728 int64 = 0

