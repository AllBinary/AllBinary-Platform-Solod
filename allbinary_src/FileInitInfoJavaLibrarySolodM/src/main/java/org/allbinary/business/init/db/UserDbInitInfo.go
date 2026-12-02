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
// jpackage org.allbinary.business.init.db
// jclass UserDbInitInfo extends DbInitInfo
var UserDbInitInfo__sinit int64 = 0
var UserDbInitInfo__sv_INITFILE int64 = 0
func UserDbInitInfo__sget_INITFILE() int64 {
	UserDbInitInfo__clinit()
	return UserDbInitInfo__sv_INITFILE
	return 0
}
func UserDbInitInfo__sset_INITFILE(v int64) int64 {
	UserDbInitInfo__clinit()
	UserDbInitInfo__sv_INITFILE = v
	return v
	return 0
}
func UserDbInitInfo__clinit() int64 {
	if (UserDbInitInfo__sinit != 0) {
		return 0
	}
	UserDbInitInfo__sinit = 1
	DbInitInfo__clinit()
	UserDbInitInfo__sv_INITFILE = jr_literal(&jls_eba17beb43e6, "userdbinitdata.dat")
	return 0
	return 0
}
func UserDbInitInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func UserDbInitInfo__init_0(this int64) int64 {
	DbInitInfo__init_2(this, UserDbInitInfo__uget_INITFILE(this), 1)
	if (jexc != 0) {
		return 0
	}
	UserDbInitInfo__initFields(this)
	return 0
	return 0
}
func UserDbInitInfo__new_0() int64 {
	UserDbInitInfo__clinit()
	var this int64 = jnew(jcid_UserDbInitInfo, jsize_UserDbInitInfo)
	_ = this
	UserDbInitInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserDbInitInfo__init_1(this int64, p_read int64) int64 {
	var l_read int64 = p_read
	_ = l_read
	DbInitInfo__init_2(this, UserDbInitInfo__uget_INITFILE(this), l_read)
	if (jexc != 0) {
		return 0
	}
	UserDbInitInfo__initFields(this)
	return 0
	return 0
}
func UserDbInitInfo__new_1(p_read int64) int64 {
	UserDbInitInfo__clinit()
	var this int64 = jnew(jcid_UserDbInitInfo, jsize_UserDbInitInfo)
	_ = this
	UserDbInitInfo__init_1(this, p_read)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_eba17beb43e6 int64 = 0

