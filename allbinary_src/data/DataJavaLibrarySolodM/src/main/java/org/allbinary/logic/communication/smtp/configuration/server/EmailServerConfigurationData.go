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
// jpackage org.allbinary.logic.communication.smtp.configuration.server
// jclass EmailServerConfigurationData extends Object
var EmailServerConfigurationData__sinit int64 = 0
var EmailServerConfigurationData__sv_NAME int64 = 0
func EmailServerConfigurationData__sget_NAME() int64 {
	EmailServerConfigurationData__clinit()
	return EmailServerConfigurationData__sv_NAME
	return 0
}
func EmailServerConfigurationData__sset_NAME(v int64) int64 {
	EmailServerConfigurationData__clinit()
	EmailServerConfigurationData__sv_NAME = v
	return v
	return 0
}
var EmailServerConfigurationData__sv_SERVER int64 = 0
func EmailServerConfigurationData__sget_SERVER() int64 {
	EmailServerConfigurationData__clinit()
	return EmailServerConfigurationData__sv_SERVER
	return 0
}
func EmailServerConfigurationData__sset_SERVER(v int64) int64 {
	EmailServerConfigurationData__clinit()
	EmailServerConfigurationData__sv_SERVER = v
	return v
	return 0
}
var EmailServerConfigurationData__sv_ACCOUNT int64 = 0
func EmailServerConfigurationData__sget_ACCOUNT() int64 {
	EmailServerConfigurationData__clinit()
	return EmailServerConfigurationData__sv_ACCOUNT
	return 0
}
func EmailServerConfigurationData__sset_ACCOUNT(v int64) int64 {
	EmailServerConfigurationData__clinit()
	EmailServerConfigurationData__sv_ACCOUNT = v
	return v
	return 0
}
var EmailServerConfigurationData__sv_PASSWORD int64 = 0
func EmailServerConfigurationData__sget_PASSWORD() int64 {
	EmailServerConfigurationData__clinit()
	return EmailServerConfigurationData__sv_PASSWORD
	return 0
}
func EmailServerConfigurationData__sset_PASSWORD(v int64) int64 {
	EmailServerConfigurationData__clinit()
	EmailServerConfigurationData__sv_PASSWORD = v
	return v
	return 0
}
func EmailServerConfigurationData__clinit() int64 {
	if (EmailServerConfigurationData__sinit != 0) {
		return 0
	}
	EmailServerConfigurationData__sinit = 1
	Object__clinit()
	EmailServerConfigurationData__sv_NAME = jr_literal(&jls_7e750bcf4096, "EMAIL_SERVER_CONFIGURATION_NAME")
	EmailServerConfigurationData__sv_SERVER = jr_literal(&jls_9b564d4b42d1, "EMAIL_SERVER_CONFIGURATION_SERVER")
	EmailServerConfigurationData__sv_ACCOUNT = jr_literal(&jls_a06023abb2c5, "EMAIL_SERVER_CONFIGURATION_ACCOUNT")
	EmailServerConfigurationData__sv_PASSWORD = jr_literal(&jls_591dc0ef4c86, "EMAIL_SERVER_CONFIGURATION_PASSWORD")
	return 0
	return 0
}
func EmailServerConfigurationData__initFields(this int64) int64 {
	return 0
	return 0
}
func EmailServerConfigurationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	EmailServerConfigurationData__initFields(this)
	return 0
	return 0
}
func EmailServerConfigurationData__new_0() int64 {
	EmailServerConfigurationData__clinit()
	var this int64 = jnew(jcid_EmailServerConfigurationData, jsize_EmailServerConfigurationData)
	_ = this
	EmailServerConfigurationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7e750bcf4096 int64 = 0
var jls_9b564d4b42d1 int64 = 0
var jls_a06023abb2c5 int64 = 0
var jls_591dc0ef4c86 int64 = 0

