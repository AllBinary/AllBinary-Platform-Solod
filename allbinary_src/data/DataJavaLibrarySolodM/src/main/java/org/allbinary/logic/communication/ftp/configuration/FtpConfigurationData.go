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
// jpackage org.allbinary.logic.communication.ftp.configuration
// jclass FtpConfigurationData extends Object
var FtpConfigurationData__sinit int64 = 0
var FtpConfigurationData__sv_NAME int64 = 0
func FtpConfigurationData__sget_NAME() int64 {
	FtpConfigurationData__clinit()
	return FtpConfigurationData__sv_NAME
	return 0
}
func FtpConfigurationData__sset_NAME(v int64) int64 {
	FtpConfigurationData__clinit()
	FtpConfigurationData__sv_NAME = v
	return v
	return 0
}
var FtpConfigurationData__sv_SERVER int64 = 0
func FtpConfigurationData__sget_SERVER() int64 {
	FtpConfigurationData__clinit()
	return FtpConfigurationData__sv_SERVER
	return 0
}
func FtpConfigurationData__sset_SERVER(v int64) int64 {
	FtpConfigurationData__clinit()
	FtpConfigurationData__sv_SERVER = v
	return v
	return 0
}
var FtpConfigurationData__sv_PATH int64 = 0
func FtpConfigurationData__sget_PATH() int64 {
	FtpConfigurationData__clinit()
	return FtpConfigurationData__sv_PATH
	return 0
}
func FtpConfigurationData__sset_PATH(v int64) int64 {
	FtpConfigurationData__clinit()
	FtpConfigurationData__sv_PATH = v
	return v
	return 0
}
var FtpConfigurationData__sv_USERNAME int64 = 0
func FtpConfigurationData__sget_USERNAME() int64 {
	FtpConfigurationData__clinit()
	return FtpConfigurationData__sv_USERNAME
	return 0
}
func FtpConfigurationData__sset_USERNAME(v int64) int64 {
	FtpConfigurationData__clinit()
	FtpConfigurationData__sv_USERNAME = v
	return v
	return 0
}
var FtpConfigurationData__sv_PASSWORD int64 = 0
func FtpConfigurationData__sget_PASSWORD() int64 {
	FtpConfigurationData__clinit()
	return FtpConfigurationData__sv_PASSWORD
	return 0
}
func FtpConfigurationData__sset_PASSWORD(v int64) int64 {
	FtpConfigurationData__clinit()
	FtpConfigurationData__sv_PASSWORD = v
	return v
	return 0
}
func FtpConfigurationData__clinit() int64 {
	if (FtpConfigurationData__sinit != 0) {
		return 0
	}
	FtpConfigurationData__sinit = 1
	Object__clinit()
	FtpConfigurationData__sv_NAME = jr_literal(&jls_261b2e1cd28e, "FTP_NAME")
	FtpConfigurationData__sv_SERVER = jr_literal(&jls_41006904b2e7, "FTP_SERVER")
	FtpConfigurationData__sv_PATH = jr_literal(&jls_521cfe422154, "FTP_PATH")
	FtpConfigurationData__sv_USERNAME = jr_literal(&jls_7ffcfb917521, "FTP_USERNAME")
	FtpConfigurationData__sv_PASSWORD = jr_literal(&jls_6b7eacd1aa8e, "FTP_PASSWORD")
	return 0
	return 0
}
func FtpConfigurationData__initFields(this int64) int64 {
	return 0
	return 0
}
func FtpConfigurationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FtpConfigurationData__initFields(this)
	return 0
	return 0
}
func FtpConfigurationData__new_0() int64 {
	FtpConfigurationData__clinit()
	var this int64 = jnew(jcid_FtpConfigurationData, jsize_FtpConfigurationData)
	_ = this
	FtpConfigurationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_261b2e1cd28e int64 = 0
var jls_41006904b2e7 int64 = 0
var jls_521cfe422154 int64 = 0
var jls_7ffcfb917521 int64 = 0
var jls_6b7eacd1aa8e int64 = 0

