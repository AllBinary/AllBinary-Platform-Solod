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
// jclass FtpConfigurationMapping extends Object implements TableMappingInterface
// jfield FtpConfigurationMapping ftpConfigurationInterface
var FtpConfigurationMapping__sinit int64 = 0
func FtpConfigurationMapping__clinit() int64 {
	if (FtpConfigurationMapping__sinit != 0) {
		return 0
	}
	FtpConfigurationMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func FtpConfigurationMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func FtpConfigurationMapping__init_1(this int64, p_ftpConfigurationInterface int64) int64 {
	var l_ftpConfigurationInterface int64 = p_ftpConfigurationInterface
	_ = l_ftpConfigurationInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FtpConfigurationMapping__initFields(this)
	FtpConfigurationMapping__uset_ftpConfigurationInterface(this, l_ftpConfigurationInterface)
	return 0
	return 0
}
func FtpConfigurationMapping__new_1(p_ftpConfigurationInterface int64) int64 {
	FtpConfigurationMapping__clinit()
	var this int64 = jnew(jcid_FtpConfigurationMapping, jsize_FtpConfigurationMapping)
	_ = this
	FtpConfigurationMapping__init_1(this, p_ftpConfigurationInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FtpConfigurationMapping__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, FtpConfigurationData__sget_SERVER(), jm_getServer_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, FtpConfigurationData__sget_USERNAME(), jm_getUserName_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, FtpConfigurationData__sget_PASSWORD(), jm_getPassword_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, FtpConfigurationData__sget_PATH(), jm_getPath_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func FtpConfigurationMapping__m_getKey_0(this int64) int64 {
	return FtpConfigurationData__sget_NAME()
	return 0
	return 0
}
func FtpConfigurationMapping__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getServer_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getUserName_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getPassword_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getPath_0(FtpConfigurationMapping__uget_ftpConfigurationInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}

