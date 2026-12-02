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
// jpackage org.allbinary.logic.communication.log.config.type
// jclass LogConfigTypeData extends Object
// jfield LogConfigTypeData NAME DESCRIPTION
var LogConfigTypeData__sinit int64 = 0
var LogConfigTypeData__sv_instance int64 = 0
func LogConfigTypeData__sget_instance() int64 {
	LogConfigTypeData__clinit()
	return LogConfigTypeData__sv_instance
	return 0
}
func LogConfigTypeData__sset_instance(v int64) int64 {
	LogConfigTypeData__clinit()
	LogConfigTypeData__sv_instance = v
	return v
	return 0
}
func LogConfigTypeData__clinit() int64 {
	if (LogConfigTypeData__sinit != 0) {
		return 0
	}
	LogConfigTypeData__sinit = 1
	Object__clinit()
	LogConfigTypeData__sv_instance = LogConfigTypeData__new_0()
	return 0
	return 0
}
func LogConfigTypeData__initFields(this int64) int64 {
	LogConfigTypeData__uset_NAME(this, jr_literal(&jls_cba677cbaa8e, "LOG_CONFIG_TYPE_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeData__uset_DESCRIPTION(this, jr_literal(&jls_38b6855a63ad, "LOG_CONFIG_TYPE_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigTypeData__s_getInstance_0() int64 {
	LogConfigTypeData__clinit()
	return LogConfigTypeData__sget_instance()
	return 0
	return 0
}
func LogConfigTypeData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogConfigTypeData__initFields(this)
	return 0
	return 0
}
func LogConfigTypeData__new_0() int64 {
	LogConfigTypeData__clinit()
	var this int64 = jnew(jcid_LogConfigTypeData, jsize_LogConfigTypeData)
	_ = this
	LogConfigTypeData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_cba677cbaa8e int64 = 0
var jls_38b6855a63ad int64 = 0

