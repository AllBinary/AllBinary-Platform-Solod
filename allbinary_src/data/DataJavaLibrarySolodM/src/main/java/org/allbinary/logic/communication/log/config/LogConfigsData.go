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
// jclass LogConfigsData extends Object
// jfield LogConfigsData NAME
var LogConfigsData__sinit int64 = 0
var LogConfigsData__sv_instance int64 = 0
func LogConfigsData__sget_instance() int64 {
	LogConfigsData__clinit()
	return LogConfigsData__sv_instance
	return 0
}
func LogConfigsData__sset_instance(v int64) int64 {
	LogConfigsData__clinit()
	LogConfigsData__sv_instance = v
	return v
	return 0
}
func LogConfigsData__clinit() int64 {
	if (LogConfigsData__sinit != 0) {
		return 0
	}
	LogConfigsData__sinit = 1
	Object__clinit()
	LogConfigsData__sv_instance = LogConfigsData__new_0()
	return 0
	return 0
}
func LogConfigsData__initFields(this int64) int64 {
	LogConfigsData__uset_NAME(this, jr_literal(&jls_fc19853b43a9, "LOG_CONFIGS_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogConfigsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return LogConfigsData__initFields(this)
	return 0
}
func LogConfigsData__new_0() int64 {
	LogConfigsData__clinit()
	var this int64 = jnew(jcid_LogConfigsData, jsize_LogConfigsData)
	_ = this
	LogConfigsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogConfigsData__s_getInstance_0() int64 {
	LogConfigsData__clinit()
	return LogConfigsData__sget_instance()
	return 0
	return 0
}
var jls_fc19853b43a9 int64 = 0

