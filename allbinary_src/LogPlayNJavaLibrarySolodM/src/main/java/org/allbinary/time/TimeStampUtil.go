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
// jpackage org.allbinary.time
// jclass TimeStampUtil extends Object
var TimeStampUtil__sinit int64 = 0
var TimeStampUtil__sv_instance int64 = 0
func TimeStampUtil__sget_instance() int64 {
	TimeStampUtil__clinit()
	return TimeStampUtil__sv_instance
	return 0
}
func TimeStampUtil__sset_instance(v int64) int64 {
	TimeStampUtil__clinit()
	TimeStampUtil__sv_instance = v
	return v
	return 0
}
func TimeStampUtil__clinit() int64 {
	if (TimeStampUtil__sinit != 0) {
		return 0
	}
	TimeStampUtil__sinit = 1
	Object__clinit()
	TimeStampUtil__sv_instance = TimeStampUtil__new_0()
	return 0
	return 0
}
func TimeStampUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func TimeStampUtil__s_getInstance_0() int64 {
	TimeStampUtil__clinit()
	return TimeStampUtil__sget_instance()
	return 0
	return 0
}
func TimeStampUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TimeStampUtil__initFields(this)
	return 0
	return 0
}
func TimeStampUtil__new_0() int64 {
	TimeStampUtil__clinit()
	var this int64 = jnew(jcid_TimeStampUtil, jsize_TimeStampUtil)
	_ = this
	TimeStampUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeStampUtil__m_getAsString_0(this int64) int64 {
	var l_simpleDataFormat int64 = DateTimeFormat__s_getFormat_1__hS(jr_literal(&jls_6e944bf472d2, "yyyy-MM-dd HH:mm:ss.SSS"))
	_ = l_simpleDataFormat
	if (jexc != 0) {
		return 0
	}
	var l_date int64 = Date__new_0()
	_ = l_date
	if (jexc != 0) {
		return 0
	}
	return jm_format_1__hO(l_simpleDataFormat, l_date)
	return 0
	return 0
}
var jls_6e944bf472d2 int64 = 0

