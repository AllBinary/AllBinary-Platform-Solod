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
// jpackage org.allbinary.input.automation.configuration
// jclass InputAutomationConfigurationUtil extends Object
var InputAutomationConfigurationUtil__sinit int64 = 0
func InputAutomationConfigurationUtil__clinit() int64 {
	if (InputAutomationConfigurationUtil__sinit != 0) {
		return 0
	}
	InputAutomationConfigurationUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationConfigurationUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationConfigurationUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationConfigurationUtil__initFields(this)
	return 0
	return 0
}
func InputAutomationConfigurationUtil__new_0() int64 {
	InputAutomationConfigurationUtil__clinit()
	var this int64 = jnew(jcid_InputAutomationConfigurationUtil, jsize_InputAutomationConfigurationUtil)
	_ = this
	InputAutomationConfigurationUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationConfigurationUtil__s_getChangeEvent_1__pO(p_inputAutomationModuleInterface int64) int64 {
	InputAutomationConfigurationUtil__clinit()
	var l_inputAutomationModuleInterface int64 = p_inputAutomationModuleInterface
	_ = l_inputAutomationModuleInterface
	var l_inputAutomationModuleConfiguration int64 = InputAutomationModuleConfiguration__new_1(l_inputAutomationModuleInterface)
	_ = l_inputAutomationModuleConfiguration
	if (jexc != 0) {
		return 0
	}
	var l_inputAutomationConfigurationModuleChangeEvent int64 = InputAutomationConfigurationModuleChangeEvent__new_1(l_inputAutomationModuleConfiguration)
	_ = l_inputAutomationConfigurationModuleChangeEvent
	if (jexc != 0) {
		return 0
	}
	return l_inputAutomationConfigurationModuleChangeEvent
	return 0
	return 0
}

