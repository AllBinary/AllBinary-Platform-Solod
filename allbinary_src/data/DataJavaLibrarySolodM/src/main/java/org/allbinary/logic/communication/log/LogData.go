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
// jpackage org.allbinary.logic.communication.log
// jclass LogData extends Object
// jfield LogData MAX extension backupFileExt ALLBINARY NAME DESCRIPTION
var LogData__sinit int64 = 0
func LogData__clinit() int64 {
	if (LogData__sinit != 0) {
		return 0
	}
	LogData__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LogData__initFields(this int64) int64 {
	LogData__uset_MAX(this, 5000000)
	if (jexc != 0) {
		return 0
	}
	LogData__uset_extension(this, jr_literal(&jls_8bc6a02b08ab, "log"))
	if (jexc != 0) {
		return 0
	}
	LogData__uset_backupFileExt(this, jr_concat(jr_concat(jr_concat(jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()), jr_literal(&jls_d801b2a0aecb, "bak")), jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0())), jr_literal(&jls_0af5eca63bd2, "txt")))
	if (jexc != 0) {
		return 0
	}
	LogData__uset_ALLBINARY(this, jr_literal(&jls_b98efc1e7ae1, "allbinary"))
	if (jexc != 0) {
		return 0
	}
	LogData__uset_NAME(this, jr_literal(&jls_76e1d58820ef, "LOG_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogData__uset_DESCRIPTION(this, jr_literal(&jls_22b84ccb7046, "LOG_DESCRIPTION"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return LogData__initFields(this)
	return 0
}
func LogData__new_0() int64 {
	LogData__clinit()
	var this int64 = jnew(jcid_LogData, jsize_LogData)
	_ = this
	LogData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_8bc6a02b08ab int64 = 0
var jls_d801b2a0aecb int64 = 0
var jls_0af5eca63bd2 int64 = 0
var jls_b98efc1e7ae1 int64 = 0
var jls_76e1d58820ef int64 = 0
var jls_22b84ccb7046 int64 = 0

