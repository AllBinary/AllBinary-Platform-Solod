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
// jpackage org.allbinary.input.automation
// jclass InputAutomationData extends Object
var InputAutomationData__sinit int64 = 0
var InputAutomationData__sv_NAME int64 = 0
func InputAutomationData__sget_NAME() int64 {
	InputAutomationData__clinit()
	return InputAutomationData__sv_NAME
	return 0
}
func InputAutomationData__sset_NAME(v int64) int64 {
	InputAutomationData__clinit()
	InputAutomationData__sv_NAME = v
	return v
	return 0
}
var InputAutomationData__sv_INSTALLATION int64 = 0
func InputAutomationData__sget_INSTALLATION() int64 {
	InputAutomationData__clinit()
	return InputAutomationData__sv_INSTALLATION
	return 0
}
func InputAutomationData__sset_INSTALLATION(v int64) int64 {
	InputAutomationData__clinit()
	InputAutomationData__sv_INSTALLATION = v
	return v
	return 0
}
func InputAutomationData__clinit() int64 {
	if (InputAutomationData__sinit != 0) {
		return 0
	}
	InputAutomationData__sinit = 1
	Object__clinit()
	InputAutomationData__sv_NAME = jr_literal(&jls_7c2cfc7d23d0, "INPUT_AUTOMATION")
	InputAutomationData__sv_INSTALLATION = jr_literal(&jls_46e9df1211c9, "INPUT_AUTOMATION_INSTALLATION")
	return 0
	return 0
}
func InputAutomationData__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationData__initFields(this)
	return 0
	return 0
}
func InputAutomationData__new_0() int64 {
	InputAutomationData__clinit()
	var this int64 = jnew(jcid_InputAutomationData, jsize_InputAutomationData)
	_ = this
	InputAutomationData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7c2cfc7d23d0 int64 = 0
var jls_46e9df1211c9 int64 = 0

