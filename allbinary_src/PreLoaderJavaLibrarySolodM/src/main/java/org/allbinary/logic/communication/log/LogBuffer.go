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
// jclass LogBuffer extends Object
// jfield LogBuffer logUtil logEntryVector
var LogBuffer__sinit int64 = 0
func LogBuffer__clinit() int64 {
	if (LogBuffer__sinit != 0) {
		return 0
	}
	LogBuffer__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LogBuffer__initFields(this int64) int64 {
	LogBuffer__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogBuffer__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogBuffer__initFields(this)
	LogBuffer__uset_logEntryVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogBuffer__new_0() int64 {
	LogBuffer__clinit()
	var this int64 = jnew(jcid_LogBuffer, jsize_LogBuffer)
	_ = this
	LogBuffer__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogBuffer__m_add_1__pO(this int64, p_log int64) int64 {
	var l_log int64 = p_log
	_ = l_log
	jm_add_1__hO(LogBuffer__uget_logEntryVector(this), l_log)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogBuffer__m_logAll_0(this int64) int64 {
	var l_size int64 = jm_size_0(LogBuffer__uget_logEntryVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68526 bool = true
		_ = jfirst_N68526
		for {
			if (!jfirst_N68526) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68526 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_log int64 = jm_get_1__hI(LogBuffer__uget_logEntryVector(this), l_index)
			_ = l_log
			if (jexc != 0) {
				break
			}
			jm_putL_1__hO(LogBuffer__uget_logUtil(this), l_log)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

