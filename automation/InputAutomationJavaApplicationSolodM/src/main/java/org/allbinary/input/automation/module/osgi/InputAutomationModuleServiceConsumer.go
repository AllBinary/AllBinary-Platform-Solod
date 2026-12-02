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
// jpackage org.allbinary.input.automation.module.osgi
// jclass InputAutomationModuleServiceConsumer extends InputAutomationServiceConsumer
var InputAutomationModuleServiceConsumer__sinit int64 = 0
func InputAutomationModuleServiceConsumer__clinit() int64 {
	if (InputAutomationModuleServiceConsumer__sinit != 0) {
		return 0
	}
	InputAutomationModuleServiceConsumer__sinit = 1
	InputAutomationServiceConsumer__clinit()
	return 0
	return 0
}
func InputAutomationModuleServiceConsumer__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationModuleServiceConsumer__init_1(this int64, p_bundleContext int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	InputAutomationServiceConsumer__init_3(this, jm_getName_0(jr_literal(&jls_a26ebfa0a236, "InputAutomationModuleServiceInterface")), l_bundleContext, InputAutomationModuleOSGIServiceVisitor__new_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleServiceConsumer__initFields(this)
	return 0
	return 0
}
func InputAutomationModuleServiceConsumer__new_1(p_bundleContext int64) int64 {
	InputAutomationModuleServiceConsumer__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleServiceConsumer, jsize_InputAutomationModuleServiceConsumer)
	_ = this
	InputAutomationModuleServiceConsumer__init_1(this, p_bundleContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_a26ebfa0a236 int64 = 0

