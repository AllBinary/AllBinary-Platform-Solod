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
// jclass UserRoleData extends Object
var UserRoleData__sinit int64 = 0
var UserRoleData__sv_NAME int64 = 0
func UserRoleData__sget_NAME() int64 {
	UserRoleData__clinit()
	return UserRoleData__sv_NAME
	return 0
}
func UserRoleData__sset_NAME(v int64) int64 {
	UserRoleData__clinit()
	UserRoleData__sv_NAME = v
	return v
	return 0
}
func UserRoleData__clinit() int64 {
	if (UserRoleData__sinit != 0) {
		return 0
	}
	UserRoleData__sinit = 1
	Object__clinit()
	UserRoleData__sv_NAME = jr_literal(&jls_33a67d1f4025, "ROLE")
	return 0
	return 0
}
func UserRoleData__initFields(this int64) int64 {
	return 0
	return 0
}
func UserRoleData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserRoleData__initFields(this)
	return 0
	return 0
}
func UserRoleData__new_0() int64 {
	UserRoleData__clinit()
	var this int64 = jnew(jcid_UserRoleData, jsize_UserRoleData)
	_ = this
	UserRoleData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_33a67d1f4025 int64 = 0

