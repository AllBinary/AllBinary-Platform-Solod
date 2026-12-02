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
// jclass QuoteRequestHelperFactory extends Object implements TagHelperFactoryInterface
var QuoteRequestHelperFactory__sinit int64 = 0
var QuoteRequestHelperFactory__sv_CLASSNAME int64 = 0
func QuoteRequestHelperFactory__sget_CLASSNAME() int64 {
	QuoteRequestHelperFactory__clinit()
	return QuoteRequestHelperFactory__sv_CLASSNAME
	return 0
}
func QuoteRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	QuoteRequestHelperFactory__clinit()
	QuoteRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var QuoteRequestHelperFactory__sv_FACTORYNAME int64 = 0
func QuoteRequestHelperFactory__sget_FACTORYNAME() int64 {
	QuoteRequestHelperFactory__clinit()
	return QuoteRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func QuoteRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	QuoteRequestHelperFactory__clinit()
	QuoteRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func QuoteRequestHelperFactory__clinit() int64 {
	if (QuoteRequestHelperFactory__sinit != 0) {
		return 0
	}
	QuoteRequestHelperFactory__sinit = 1
	Object__clinit()
	QuoteRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_83d2df80cb50, "admin.taghelpers.QuoteRequestHelper")
	QuoteRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_f41a5d6a0e27, "QuodeRequestHelperFactory")
	return 0
	return 0
}
func QuoteRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func QuoteRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	QuoteRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func QuoteRequestHelperFactory__new_0() int64 {
	QuoteRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_QuoteRequestHelperFactory, jsize_QuoteRequestHelperFactory)
	_ = this
	QuoteRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func QuoteRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(QuoteRequestHelperFactory__uget_FACTORYNAME(this), QuoteRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_83d2df80cb50 int64 = 0
var jls_f41a5d6a0e27 int64 = 0

