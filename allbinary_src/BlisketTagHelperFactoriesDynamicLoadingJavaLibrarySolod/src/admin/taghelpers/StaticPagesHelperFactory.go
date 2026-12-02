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
// jclass StaticPagesHelperFactory extends Object implements TagHelperFactoryInterface
var StaticPagesHelperFactory__sinit int64 = 0
var StaticPagesHelperFactory__sv_CLASSNAME int64 = 0
func StaticPagesHelperFactory__sget_CLASSNAME() int64 {
	StaticPagesHelperFactory__clinit()
	return StaticPagesHelperFactory__sv_CLASSNAME
	return 0
}
func StaticPagesHelperFactory__sset_CLASSNAME(v int64) int64 {
	StaticPagesHelperFactory__clinit()
	StaticPagesHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var StaticPagesHelperFactory__sv_FACTORYNAME int64 = 0
func StaticPagesHelperFactory__sget_FACTORYNAME() int64 {
	StaticPagesHelperFactory__clinit()
	return StaticPagesHelperFactory__sv_FACTORYNAME
	return 0
}
func StaticPagesHelperFactory__sset_FACTORYNAME(v int64) int64 {
	StaticPagesHelperFactory__clinit()
	StaticPagesHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func StaticPagesHelperFactory__clinit() int64 {
	if (StaticPagesHelperFactory__sinit != 0) {
		return 0
	}
	StaticPagesHelperFactory__sinit = 1
	Object__clinit()
	StaticPagesHelperFactory__sv_CLASSNAME = jr_literal(&jls_c62b8543de98, "admin.taghelpers.StaticPagesHelper")
	StaticPagesHelperFactory__sv_FACTORYNAME = jr_literal(&jls_571053bc5922, "StaticPagesHelperFactory")
	return 0
	return 0
}
func StaticPagesHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func StaticPagesHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StaticPagesHelperFactory__initFields(this)
	return 0
	return 0
}
func StaticPagesHelperFactory__new_0() int64 {
	StaticPagesHelperFactory__clinit()
	var this int64 = jnew(jcid_StaticPagesHelperFactory, jsize_StaticPagesHelperFactory)
	_ = this
	StaticPagesHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StaticPagesHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(StaticPagesHelperFactory__uget_FACTORYNAME(this), StaticPagesHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_c62b8543de98 int64 = 0
var jls_571053bc5922 int64 = 0

