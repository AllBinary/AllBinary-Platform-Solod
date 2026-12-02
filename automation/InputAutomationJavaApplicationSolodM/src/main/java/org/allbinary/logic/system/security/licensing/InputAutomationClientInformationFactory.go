//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.logic.system.security.licensing
// jclass InputAutomationClientInformationFactory extends Object
var InputAutomationClientInformationFactory__sinit int64 = 0
var InputAutomationClientInformationFactory__sv_instance int64 = 0
func InputAutomationClientInformationFactory__sget_instance() int64 {
	InputAutomationClientInformationFactory__clinit()
	return InputAutomationClientInformationFactory__sv_instance
	return 0
}
func InputAutomationClientInformationFactory__sset_instance(v int64) int64 {
	InputAutomationClientInformationFactory__clinit()
	InputAutomationClientInformationFactory__sv_instance = v
	return v
	return 0
}
func InputAutomationClientInformationFactory__clinit() int64 {
	if (InputAutomationClientInformationFactory__sinit != 0) {
		return 0
	}
	InputAutomationClientInformationFactory__sinit = 1
	Object__clinit()
	InputAutomationClientInformationFactory__sv_instance = InputAutomationClientInformation__new_0()
	return 0
	return 0
}
func InputAutomationClientInformationFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationClientInformationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return InputAutomationClientInformationFactory__initFields(this)
	return 0
}
func InputAutomationClientInformationFactory__new_0() int64 {
	InputAutomationClientInformationFactory__clinit()
	var this int64 = jnew(jcid_InputAutomationClientInformationFactory, jsize_InputAutomationClientInformationFactory)
	_ = this
	InputAutomationClientInformationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationClientInformationFactory__s_getInstance_0() int64 {
	InputAutomationClientInformationFactory__clinit()
	return InputAutomationClientInformationFactory__sget_instance()
	return 0
	return 0
}

