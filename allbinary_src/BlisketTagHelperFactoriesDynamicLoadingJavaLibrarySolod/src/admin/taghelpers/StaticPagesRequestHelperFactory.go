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
// jclass StaticPagesRequestHelperFactory extends Object implements TagHelperFactoryInterface
var StaticPagesRequestHelperFactory__sinit int64 = 0
var StaticPagesRequestHelperFactory__sv_CLASSNAME int64 = 0
func StaticPagesRequestHelperFactory__sget_CLASSNAME() int64 {
	StaticPagesRequestHelperFactory__clinit()
	return StaticPagesRequestHelperFactory__sv_CLASSNAME
	return 0
}
func StaticPagesRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	StaticPagesRequestHelperFactory__clinit()
	StaticPagesRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var StaticPagesRequestHelperFactory__sv_FACTORYNAME int64 = 0
func StaticPagesRequestHelperFactory__sget_FACTORYNAME() int64 {
	StaticPagesRequestHelperFactory__clinit()
	return StaticPagesRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func StaticPagesRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	StaticPagesRequestHelperFactory__clinit()
	StaticPagesRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func StaticPagesRequestHelperFactory__clinit() int64 {
	if (StaticPagesRequestHelperFactory__sinit != 0) {
		return 0
	}
	StaticPagesRequestHelperFactory__sinit = 1
	Object__clinit()
	StaticPagesRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_3a71f73cdb99, "admin.taghelpers.StaticPagesRequestHelper")
	StaticPagesRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1ecacc603ebe, "StaticPagesRequestHelperFactory")
	return 0
	return 0
}
func StaticPagesRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func StaticPagesRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StaticPagesRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func StaticPagesRequestHelperFactory__new_0() int64 {
	StaticPagesRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_StaticPagesRequestHelperFactory, jsize_StaticPagesRequestHelperFactory)
	_ = this
	StaticPagesRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StaticPagesRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(StaticPagesRequestHelperFactory__uget_FACTORYNAME(this), StaticPagesRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_3a71f73cdb99 int64 = 0
var jls_1ecacc603ebe int64 = 0

