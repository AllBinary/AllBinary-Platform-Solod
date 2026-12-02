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
// jclass AuthenticationHelperFactory extends Object implements TagHelperFactoryInterface
var AuthenticationHelperFactory__sinit int64 = 0
var AuthenticationHelperFactory__sv_CLASSNAME int64 = 0
func AuthenticationHelperFactory__sget_CLASSNAME() int64 {
	AuthenticationHelperFactory__clinit()
	return AuthenticationHelperFactory__sv_CLASSNAME
	return 0
}
func AuthenticationHelperFactory__sset_CLASSNAME(v int64) int64 {
	AuthenticationHelperFactory__clinit()
	AuthenticationHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var AuthenticationHelperFactory__sv_FACTORYNAME int64 = 0
func AuthenticationHelperFactory__sget_FACTORYNAME() int64 {
	AuthenticationHelperFactory__clinit()
	return AuthenticationHelperFactory__sv_FACTORYNAME
	return 0
}
func AuthenticationHelperFactory__sset_FACTORYNAME(v int64) int64 {
	AuthenticationHelperFactory__clinit()
	AuthenticationHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func AuthenticationHelperFactory__clinit() int64 {
	if (AuthenticationHelperFactory__sinit != 0) {
		return 0
	}
	AuthenticationHelperFactory__sinit = 1
	Object__clinit()
	AuthenticationHelperFactory__sv_CLASSNAME = jr_literal(&jls_361e0d440fc5, "admin.taghelpers.AuthenticationHelper")
	AuthenticationHelperFactory__sv_FACTORYNAME = jr_literal(&jls_79f28f5cd38b, "AuthenticationHelperFactory")
	return 0
	return 0
}
func AuthenticationHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AuthenticationHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelperFactory__initFields(this)
	return 0
	return 0
}
func AuthenticationHelperFactory__new_0() int64 {
	AuthenticationHelperFactory__clinit()
	var this int64 = jnew(jcid_AuthenticationHelperFactory, jsize_AuthenticationHelperFactory)
	_ = this
	AuthenticationHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(AuthenticationHelperFactory__uget_FACTORYNAME(this), AuthenticationHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
func AuthenticationHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_httpServletRequest int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	return HelperFactory__s_getInstance_4__hSSOO(AuthenticationHelperFactory__uget_FACTORYNAME(this), AuthenticationHelperFactory__uget_CLASSNAME(this), l_hashMap, l_httpServletRequest)
	return 0
	return 0
}
var jls_361e0d440fc5 int64 = 0
var jls_79f28f5cd38b int64 = 0

