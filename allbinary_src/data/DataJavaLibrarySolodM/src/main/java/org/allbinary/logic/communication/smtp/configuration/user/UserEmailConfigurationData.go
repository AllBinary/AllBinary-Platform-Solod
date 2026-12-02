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
// jpackage org.allbinary.logic.communication.smtp.configuration.user
// jclass UserEmailConfigurationData extends Object
var UserEmailConfigurationData__sinit int64 = 0
var UserEmailConfigurationData__sv_NAME int64 = 0
func UserEmailConfigurationData__sget_NAME() int64 {
	UserEmailConfigurationData__clinit()
	return UserEmailConfigurationData__sv_NAME
	return 0
}
func UserEmailConfigurationData__sset_NAME(v int64) int64 {
	UserEmailConfigurationData__clinit()
	UserEmailConfigurationData__sv_NAME = v
	return v
	return 0
}
func UserEmailConfigurationData__clinit() int64 {
	if (UserEmailConfigurationData__sinit != 0) {
		return 0
	}
	UserEmailConfigurationData__sinit = 1
	Object__clinit()
	UserEmailConfigurationData__sv_NAME = jr_literal(&jls_6e17ce2f805d, "USER_EMAIL_CONFIGURATION_NAME")
	return 0
	return 0
}
func UserEmailConfigurationData__initFields(this int64) int64 {
	return 0
	return 0
}
func UserEmailConfigurationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserEmailConfigurationData__initFields(this)
	return 0
	return 0
}
func UserEmailConfigurationData__new_0() int64 {
	UserEmailConfigurationData__clinit()
	var this int64 = jnew(jcid_UserEmailConfigurationData, jsize_UserEmailConfigurationData)
	_ = this
	UserEmailConfigurationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_6e17ce2f805d int64 = 0

