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
// jpackage org.allbinary.input.automation.actions.script.condition
// jclass TimeIntervalActionScriptConditionData extends Object
var TimeIntervalActionScriptConditionData__sinit int64 = 0
var TimeIntervalActionScriptConditionData__sv_NAME int64 = 0
func TimeIntervalActionScriptConditionData__sget_NAME() int64 {
	TimeIntervalActionScriptConditionData__clinit()
	return TimeIntervalActionScriptConditionData__sv_NAME
	return 0
}
func TimeIntervalActionScriptConditionData__sset_NAME(v int64) int64 {
	TimeIntervalActionScriptConditionData__clinit()
	TimeIntervalActionScriptConditionData__sv_NAME = v
	return v
	return 0
}
var TimeIntervalActionScriptConditionData__sv_TIME int64 = 0
func TimeIntervalActionScriptConditionData__sget_TIME() int64 {
	TimeIntervalActionScriptConditionData__clinit()
	return TimeIntervalActionScriptConditionData__sv_TIME
	return 0
}
func TimeIntervalActionScriptConditionData__sset_TIME(v int64) int64 {
	TimeIntervalActionScriptConditionData__clinit()
	TimeIntervalActionScriptConditionData__sv_TIME = v
	return v
	return 0
}
func TimeIntervalActionScriptConditionData__clinit() int64 {
	if (TimeIntervalActionScriptConditionData__sinit != 0) {
		return 0
	}
	TimeIntervalActionScriptConditionData__sinit = 1
	Object__clinit()
	TimeIntervalActionScriptConditionData__sv_NAME = jr_literal(&jls_efb3bbc1e77b, "TIME_INTERVAL_ACTION_CONDITION_NAME")
	TimeIntervalActionScriptConditionData__sv_TIME = jr_literal(&jls_4c132f7d9d86, "TIME_INTERVAL_ACTION_CONDITION_TIME")
	return 0
	return 0
}
func TimeIntervalActionScriptConditionData__initFields(this int64) int64 {
	return 0
	return 0
}
func TimeIntervalActionScriptConditionData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TimeIntervalActionScriptConditionData__initFields(this)
	return 0
	return 0
}
func TimeIntervalActionScriptConditionData__new_0() int64 {
	TimeIntervalActionScriptConditionData__clinit()
	var this int64 = jnew(jcid_TimeIntervalActionScriptConditionData, jsize_TimeIntervalActionScriptConditionData)
	_ = this
	TimeIntervalActionScriptConditionData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_efb3bbc1e77b int64 = 0
var jls_4c132f7d9d86 int64 = 0

