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
// jpackage org.allbinary.business.user.role
// jclass BasicUserRoleData extends Object
var BasicUserRoleData__sinit int64 = 0
var BasicUserRoleData__sv_NAME int64 = 0
func BasicUserRoleData__sget_NAME() int64 {
	BasicUserRoleData__clinit()
	return BasicUserRoleData__sv_NAME
	return 0
}
func BasicUserRoleData__sset_NAME(v int64) int64 {
	BasicUserRoleData__clinit()
	BasicUserRoleData__sv_NAME = v
	return v
	return 0
}
func BasicUserRoleData__clinit() int64 {
	if (BasicUserRoleData__sinit != 0) {
		return 0
	}
	BasicUserRoleData__sinit = 1
	Object__clinit()
	BasicUserRoleData__sv_NAME = jr_literal(&jls_7a1911d1874a, "BASIC_USER_ROLE_NAME")
	return 0
	return 0
}
func BasicUserRoleData__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicUserRoleData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicUserRoleData__initFields(this)
	return 0
	return 0
}
func BasicUserRoleData__new_0() int64 {
	BasicUserRoleData__clinit()
	var this int64 = jnew(jcid_BasicUserRoleData, jsize_BasicUserRoleData)
	_ = this
	BasicUserRoleData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7a1911d1874a int64 = 0

