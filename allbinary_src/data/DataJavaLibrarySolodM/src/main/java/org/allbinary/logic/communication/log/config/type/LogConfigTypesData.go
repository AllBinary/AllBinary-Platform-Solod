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
// jclass LogConfigTypesData extends Object
// jfield LogConfigTypesData NAME DESCRIPTION
var LogConfigTypesData__sinit int64 = 0
var LogConfigTypesData__sv_instance int64 = 0
func LogConfigTypesData__sget_instance() int64 {
	LogConfigTypesData__clinit()
	return LogConfigTypesData__sv_instance
	return 0
}
func LogConfigTypesData__sset_instance(v int64) int64 {
	LogConfigTypesData__clinit()
	LogConfigTypesData__sv_instance = v
	return v
	return 0
}
func LogConfigTypesData__clinit() int64 {
	if (LogConfigTypesData__sinit != 0) {
		return 0
	}
	LogConfigTypesData__sinit = 1
	Object__clinit()
	LogConfigTypesData__sv_instance = LogConfigTypesData__new_0()
	return 0
	return 0
}
func LogConfigTypesData__initFields(this int64) int64 {
	LogConfigTypesData__uset_NAME(this, jr_literal(&jls_3355d386ecc7, "LOG_CONFIG_TYPES_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogConfigTypesData__uset_DESCRIPTION(this, jr_literal(&jls_b2b218334081, "LOG_CONFIG_TYPES_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigTypesData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return LogConfigTypesData__initFields(this)
	return 0
}
func LogConfigTypesData__new_0() int64 {
	LogConfigTypesData__clinit()
	var this int64 = jnew(jcid_LogConfigTypesData, jsize_LogConfigTypesData)
	_ = this
	LogConfigTypesData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogConfigTypesData__s_getInstance_0() int64 {
	LogConfigTypesData__clinit()
	return LogConfigTypesData__sget_instance()
	return 0
	return 0
}
var jls_3355d386ecc7 int64 = 0
var jls_b2b218334081 int64 = 0

