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
// jclass CreateUserFactory extends Object
var CreateUserFactory__sinit int64 = 0
func CreateUserFactory__clinit() int64 {
	if (CreateUserFactory__sinit != 0) {
		return 0
	}
	CreateUserFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CreateUserFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func CreateUserFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CreateUserFactory__initFields(this)
	return 0
	return 0
}
func CreateUserFactory__new_0() int64 {
	CreateUserFactory__clinit()
	var this int64 = jnew(jcid_CreateUserFactory, jsize_CreateUserFactory)
	_ = this
	CreateUserFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreateUserFactory__s_getInstance_1__pO(p_hashMap int64) int64 {
	CreateUserFactory__clinit()
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	if jt(jb((l_hashMap != 0))) {
		var l_roleString int64 = jm_get_1__hS(l_hashMap, jm_toString_0(UserRoleData__sget_NAME()))
		_ = l_roleString
		if (jexc != 0) {
			return 0
		}
		if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_roleString))) {
			var l_role int64 = UserRoleB__s_getRole_1__hS(l_roleString)
			_ = l_role
			if (jexc != 0) {
				return 0
			}
			return jm_getInstance_1__hO(jm_getUserFactory_0(l_role), l_hashMap)
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_1a9154eb6594, "No Role Specified")))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_47d340525784, "Null HashMap")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_1a9154eb6594 int64 = 0
var jls_47d340525784 int64 = 0

