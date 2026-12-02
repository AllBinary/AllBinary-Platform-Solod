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
// jpackage org.allbinary.logic.communication.log.config
// jclass LogConfigData extends Object
// jfield LogConfigData NAME DESCRIPTION FILE
var LogConfigData__sinit int64 = 0
var LogConfigData__sv_instance int64 = 0
func LogConfigData__sget_instance() int64 {
	LogConfigData__clinit()
	return LogConfigData__sv_instance
	return 0
}
func LogConfigData__sset_instance(v int64) int64 {
	LogConfigData__clinit()
	LogConfigData__sv_instance = v
	return v
	return 0
}
func LogConfigData__clinit() int64 {
	if (LogConfigData__sinit != 0) {
		return 0
	}
	LogConfigData__sinit = 1
	Object__clinit()
	LogConfigData__sv_instance = LogConfigData__new_0()
	return 0
	return 0
}
func LogConfigData__initFields(this int64) int64 {
	LogConfigData__uset_NAME(this, jr_literal(&jls_22922d4c0716, "LOG_CONFIG_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogConfigData__uset_DESCRIPTION(this, jr_literal(&jls_b7a1f77322d6, "LOG_CONFIG_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	LogConfigData__uset_FILE(this, jr_literal(&jls_d09c32591b90, "LOG_CONFIG_FILE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigData__s_getInstance_0() int64 {
	LogConfigData__clinit()
	return LogConfigData__sget_instance()
	return 0
	return 0
}
func LogConfigData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogConfigData__initFields(this)
	return 0
	return 0
}
func LogConfigData__new_0() int64 {
	LogConfigData__clinit()
	var this int64 = jnew(jcid_LogConfigData, jsize_LogConfigData)
	_ = this
	LogConfigData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_22922d4c0716 int64 = 0
var jls_b7a1f77322d6 int64 = 0
var jls_d09c32591b90 int64 = 0

