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
// jpackage org.allbinary.input.automation.module.actions.script.condition.processors.output
// jclass ProfileActionScriptOutputFactory extends Object
var ProfileActionScriptOutputFactory__sinit int64 = 0
func ProfileActionScriptOutputFactory__clinit() int64 {
	if (ProfileActionScriptOutputFactory__sinit != 0) {
		return 0
	}
	ProfileActionScriptOutputFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ProfileActionScriptOutputFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ProfileActionScriptOutputFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ProfileActionScriptOutputFactory__initFields(this)
	return 0
	return 0
}
func ProfileActionScriptOutputFactory__new_0() int64 {
	ProfileActionScriptOutputFactory__clinit()
	var this int64 = jnew(jcid_ProfileActionScriptOutputFactory, jsize_ProfileActionScriptOutputFactory)
	_ = this
	ProfileActionScriptOutputFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ProfileActionScriptOutputFactory__s_getInstance_1__pO(p_node int64) int64 {
	ProfileActionScriptOutputFactory__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_profileActionScriptOutputInterface int64 = 0
	_ = l_profileActionScriptOutputInterface
	if jt(jb((DomSearchHelper__s_getNodeNoThrow_2__hSU(ImageActionScriptOutputData__sget_NAME(), jm_getChildNodes_0(l_node)) != 0))) {
		l_profileActionScriptOutputInterface = ImageActionScriptOutput__new_1(l_node)
		if (jexc != 0) {
			return 0
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_94b7587ffbeb, "No Such ActionScript Output")))
		if (jexc != 0) {
			return 0
		}
	}
	return l_profileActionScriptOutputInterface
	return 0
	return 0
}
var jls_94b7587ffbeb int64 = 0

