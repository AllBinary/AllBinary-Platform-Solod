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
// jpackage org.allbinary.business.time
// jclass TimeData extends Object
// jfield TimeData NAME START END
var TimeData__sinit int64 = 0
var TimeData__sv_instance int64 = 0
func TimeData__sget_instance() int64 {
	TimeData__clinit()
	return TimeData__sv_instance
	return 0
}
func TimeData__sset_instance(v int64) int64 {
	TimeData__clinit()
	TimeData__sv_instance = v
	return v
	return 0
}
func TimeData__clinit() int64 {
	if (TimeData__sinit != 0) {
		return 0
	}
	TimeData__sinit = 1
	Object__clinit()
	TimeData__sv_instance = TimeData__new_0()
	return 0
	return 0
}
func TimeData__initFields(this int64) int64 {
	TimeData__uset_NAME(this, jr_literal(&jls_07854b099780, "TIME_NAME"))
	if (jexc != 0) {
		return 0
	}
	TimeData__uset_START(this, jr_literal(&jls_2b6304411d49, "TIME_START"))
	if (jexc != 0) {
		return 0
	}
	TimeData__uset_END(this, jr_literal(&jls_02167687ce7a, "TIME_END"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeData__s_getInstance_0() int64 {
	TimeData__clinit()
	return TimeData__sget_instance()
	return 0
	return 0
}
func TimeData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TimeData__initFields(this)
	return 0
	return 0
}
func TimeData__new_0() int64 {
	TimeData__clinit()
	var this int64 = jnew(jcid_TimeData, jsize_TimeData)
	_ = this
	TimeData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_07854b099780 int64 = 0
var jls_2b6304411d49 int64 = 0
var jls_02167687ce7a int64 = 0

