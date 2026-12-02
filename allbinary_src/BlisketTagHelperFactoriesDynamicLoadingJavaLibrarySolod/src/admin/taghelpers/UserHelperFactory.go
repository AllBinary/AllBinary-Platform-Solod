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
// jclass UserHelperFactory extends Object implements TagHelperFactoryInterface
var UserHelperFactory__sinit int64 = 0
var UserHelperFactory__sv_CLASSNAME int64 = 0
func UserHelperFactory__sget_CLASSNAME() int64 {
	UserHelperFactory__clinit()
	return UserHelperFactory__sv_CLASSNAME
	return 0
}
func UserHelperFactory__sset_CLASSNAME(v int64) int64 {
	UserHelperFactory__clinit()
	UserHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var UserHelperFactory__sv_FACTORYNAME int64 = 0
func UserHelperFactory__sget_FACTORYNAME() int64 {
	UserHelperFactory__clinit()
	return UserHelperFactory__sv_FACTORYNAME
	return 0
}
func UserHelperFactory__sset_FACTORYNAME(v int64) int64 {
	UserHelperFactory__clinit()
	UserHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func UserHelperFactory__clinit() int64 {
	if (UserHelperFactory__sinit != 0) {
		return 0
	}
	UserHelperFactory__sinit = 1
	Object__clinit()
	UserHelperFactory__sv_CLASSNAME = jr_literal(&jls_39a055fa6fdc, "admin.taghelpers.UserHelper")
	UserHelperFactory__sv_FACTORYNAME = jr_literal(&jls_9d87c385695c, "UserHelperFactory")
	return 0
	return 0
}
func UserHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func UserHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserHelperFactory__initFields(this)
	return 0
	return 0
}
func UserHelperFactory__new_0() int64 {
	UserHelperFactory__clinit()
	var this int64 = jnew(jcid_UserHelperFactory, jsize_UserHelperFactory)
	_ = this
	UserHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(UserHelperFactory__uget_FACTORYNAME(this), UserHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_39a055fa6fdc int64 = 0
var jls_9d87c385695c int64 = 0

