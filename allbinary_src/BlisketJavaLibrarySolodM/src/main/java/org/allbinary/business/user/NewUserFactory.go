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
// jpackage org.allbinary.business.user
// jclass NewUserFactory extends Object
var NewUserFactory__sinit int64 = 0
func NewUserFactory__clinit() int64 {
	if (NewUserFactory__sinit != 0) {
		return 0
	}
	NewUserFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func NewUserFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func NewUserFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NewUserFactory__initFields(this)
	return 0
	return 0
}
func NewUserFactory__new_0() int64 {
	NewUserFactory__clinit()
	var this int64 = jnew(jcid_NewUserFactory, jsize_NewUserFactory)
	_ = this
	NewUserFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewUserFactory__s_getInstance_0() int64 {
	NewUserFactory__clinit()
	return User__new_0()
	return 0
	return 0
}
func NewUserFactory__s_getInstance_1__pO(p_transformInfoInterface int64) int64 {
	NewUserFactory__clinit()
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_httpTransformInfoInterface int64 = l_transformInfoInterface
	_ = l_httpTransformInfoInterface
	var l_httpServletRequest int64 = jm_getRequest_0(jm_getPageContext_0(l_httpTransformInfoInterface))
	_ = l_httpServletRequest
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_toHashMap_0(RequestParams__new_1(l_httpServletRequest))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_role int64 = jm_get_1__hS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_toString_0(UserRoleData__sget_NAME()))
	_ = l_role
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(UserRoleData__sget_NAME()), l_role)
	if (jexc != 0) {
		return 0
	}
	return CreateUserFactory__s_getInstance_1__hO(l_hashMap)
	return 0
	return 0
}
func NewUserFactory__s_getInstance_2__pOO(p_httpServletRequest int64, p_propertiesHashMap int64) int64 {
	NewUserFactory__clinit()
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	if jt(jb((l_propertiesHashMap != 0))) {
		var l_requestHashMap int64 = jm_toHashMap_0(RequestParams__new_1(l_httpServletRequest))
		_ = l_requestHashMap
		if (jexc != 0) {
			return 0
		}
		var l_roleString int64 = jm_get_1__hS(l_propertiesHashMap, jm_toString_0(UserRoleData__sget_NAME()))
		_ = l_roleString
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hSS(l_requestHashMap, jm_toString_0(UserRoleData__sget_NAME()), l_roleString)
		if (jexc != 0) {
			return 0
		}
		return CreateUserFactory__s_getInstance_1__hO(l_requestHashMap)
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_47d340525784, "Null HashMap")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_47d340525784 int64 = 0

