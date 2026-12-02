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
// jclass AuthenticationRequestHelperFactory extends Object implements TagHelperFactoryInterface
var AuthenticationRequestHelperFactory__sinit int64 = 0
var AuthenticationRequestHelperFactory__sv_CLASSNAME int64 = 0
func AuthenticationRequestHelperFactory__sget_CLASSNAME() int64 {
	AuthenticationRequestHelperFactory__clinit()
	return AuthenticationRequestHelperFactory__sv_CLASSNAME
	return 0
}
func AuthenticationRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	AuthenticationRequestHelperFactory__clinit()
	AuthenticationRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var AuthenticationRequestHelperFactory__sv_FACTORYNAME int64 = 0
func AuthenticationRequestHelperFactory__sget_FACTORYNAME() int64 {
	AuthenticationRequestHelperFactory__clinit()
	return AuthenticationRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func AuthenticationRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	AuthenticationRequestHelperFactory__clinit()
	AuthenticationRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func AuthenticationRequestHelperFactory__clinit() int64 {
	if (AuthenticationRequestHelperFactory__sinit != 0) {
		return 0
	}
	AuthenticationRequestHelperFactory__sinit = 1
	Object__clinit()
	AuthenticationRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_7e2ff3ae3bf1, "admin.taghelpers.AuthenticationRequestHelper")
	AuthenticationRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_592007134ca8, "AuthenticationRequestHelperFactory")
	return 0
	return 0
}
func AuthenticationRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AuthenticationRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func AuthenticationRequestHelperFactory__new_0() int64 {
	AuthenticationRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_AuthenticationRequestHelperFactory, jsize_AuthenticationRequestHelperFactory)
	_ = this
	AuthenticationRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(AuthenticationRequestHelperFactory__sget_FACTORYNAME(), AuthenticationRequestHelperFactory__sget_CLASSNAME(), l_hashMap, l_pageContext)
	return 0
	return 0
}
func AuthenticationRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_httpServletRequest int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	return HelperFactory__s_getInstance_4__hSSOO(AuthenticationRequestHelperFactory__sget_FACTORYNAME(), AuthenticationRequestHelperFactory__sget_CLASSNAME(), l_hashMap, l_httpServletRequest)
	return 0
	return 0
}
var jls_7e2ff3ae3bf1 int64 = 0
var jls_592007134ca8 int64 = 0

