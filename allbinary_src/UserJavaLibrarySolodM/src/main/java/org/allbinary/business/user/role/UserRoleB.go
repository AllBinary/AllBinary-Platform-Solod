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
// jclass UserRoleB extends UserRole
var UserRoleB__sinit int64 = 0
var UserRoleB__sv_roleVector int64 = 0
func UserRoleB__sget_roleVector() int64 {
	UserRoleB__clinit()
	return UserRoleB__sv_roleVector
	return 0
}
func UserRoleB__sset_roleVector(v int64) int64 {
	UserRoleB__clinit()
	UserRoleB__sv_roleVector = v
	return v
	return 0
}
func UserRoleB__clinit() int64 {
	if (UserRoleB__sinit != 0) {
		return 0
	}
	UserRoleB__sinit = 1
	UserRole__clinit()
	UserRoleB__sv_roleVector = BasicArrayListD__new_0()
	return 0
	return 0
}
func UserRoleB__initFields(this int64) int64 {
	return 0
	return 0
}
func UserRoleB__init_2(this int64, p_aBasicUserRole int64, p_aUserFactoryInterface int64) int64 {
	var l_aBasicUserRole int64 = p_aBasicUserRole
	_ = l_aBasicUserRole
	var l_aUserFactoryInterface int64 = p_aUserFactoryInterface
	_ = l_aUserFactoryInterface
	UserRole__init_2(this, l_aBasicUserRole, l_aUserFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	UserRoleB__initFields(this)
	jm_add_1__hO(UserRoleB__sget_roleVector(), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserRoleB__new_2(p_aBasicUserRole int64, p_aUserFactoryInterface int64) int64 {
	UserRoleB__clinit()
	var this int64 = jnew(jcid_UserRoleB, jsize_UserRoleB)
	_ = this
	UserRoleB__init_2(this, p_aBasicUserRole, p_aUserFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserRoleB__s_getRole_1__pS(p_role int64) int64 {
	UserRoleB__clinit()
	var l_role int64 = p_role
	_ = l_role
	UserRoleFactory__s_getInstance_0()
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_role))) {
		var l_roleVector int64 = UserRoleB__s_getAll_0()
		_ = l_roleVector
		if (jexc != 0) {
			return 0
		}
		var l_size int64 = jm_size_0(l_roleVector)
		_ = l_size
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N68735 bool = true
			_ = jfirst_N68735
			for {
				if (!jfirst_N68735) {
					l_index = ji((l_index + 1))
				}
				jfirst_N68735 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_userRole int64 = jm_get_1__hI(l_roleVector, l_index)
				_ = l_userRole
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(l_role, jm_toString_0(l_userRole)) == 0))) {
					return l_userRole
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	jthrow(Exception__new_1(jr_concat(jr_literal(&jls_3f4f567dd096, "Unable to get role - Unknown Role = "), l_role)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserRoleB__s_getAll_0() int64 {
	UserRoleB__clinit()
	UserRoleFactory__s_getInstance_0()
	if (jexc != 0) {
		return 0
	}
	return UserRoleB__sget_roleVector()
	return 0
	return 0
}
var jls_3f4f567dd096 int64 = 0

