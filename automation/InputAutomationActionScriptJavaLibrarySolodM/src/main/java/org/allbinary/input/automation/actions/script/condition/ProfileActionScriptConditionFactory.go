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
// jclass ProfileActionScriptConditionFactory extends Object
var ProfileActionScriptConditionFactory__sinit int64 = 0
func ProfileActionScriptConditionFactory__clinit() int64 {
	if (ProfileActionScriptConditionFactory__sinit != 0) {
		return 0
	}
	ProfileActionScriptConditionFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ProfileActionScriptConditionFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ProfileActionScriptConditionFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ProfileActionScriptConditionFactory__initFields(this)
	return 0
	return 0
}
func ProfileActionScriptConditionFactory__new_0() int64 {
	ProfileActionScriptConditionFactory__clinit()
	var this int64 = jnew(jcid_ProfileActionScriptConditionFactory, jsize_ProfileActionScriptConditionFactory)
	_ = this
	ProfileActionScriptConditionFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProfileActionScriptConditionFactory__s_getInstance_1__pO(p_node int64) int64 {
	ProfileActionScriptConditionFactory__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_profileActionScriptConditionInterface int64 = 0
	_ = l_profileActionScriptConditionInterface
	if jt(jb((DomSearchHelper__s_getNodeNoThrow_2__hSU(ColorAtActionScriptConditionData__sget_NAME(), jm_getChildNodes_0(l_node)) != 0))) {
		l_profileActionScriptConditionInterface = ColorAtActionScriptCondition__new_1(l_node)
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((DomSearchHelper__s_getNodeNoThrow_2__hSU(TimeIntervalActionScriptConditionData__sget_NAME(), jm_getChildNodes_0(l_node)) != 0))) {
		l_profileActionScriptConditionInterface = TimeIntervalActionScriptCondition__new_1(l_node)
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((DomSearchHelper__s_getNodeNoThrow_2__hSU(AlwaysActionScriptConditionData__sget_NAME(), jm_getChildNodes_0(l_node)) != 0))) {
		l_profileActionScriptConditionInterface = AlwaysActionScriptCondition__new_1(l_node)
		if (jexc != 0) {
			return 0
		}
	}
	return l_profileActionScriptConditionInterface
	return 0
	return 0
}

