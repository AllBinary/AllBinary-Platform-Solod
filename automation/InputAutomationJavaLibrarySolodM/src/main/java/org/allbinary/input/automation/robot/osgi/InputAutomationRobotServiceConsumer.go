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
// jpackage org.allbinary.input.automation.robot.osgi
// jclass InputAutomationRobotServiceConsumer extends InputAutomationServiceConsumer
var InputAutomationRobotServiceConsumer__sinit int64 = 0
func InputAutomationRobotServiceConsumer__clinit() int64 {
	if (InputAutomationRobotServiceConsumer__sinit != 0) {
		return 0
	}
	InputAutomationRobotServiceConsumer__sinit = 1
	InputAutomationServiceConsumer__clinit()
	return 0
	return 0
}
func InputAutomationRobotServiceConsumer__initFields(this int64) int64 {
	return 0
	return 0
}
func InputAutomationRobotServiceConsumer__init_1(this int64, p_bundleContext int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	InputAutomationServiceConsumer__init_3(this, jm_getName_0(jr_literal(&jls_7c714c1fbbe3, "InputAutomationRobotServiceInterface")), l_bundleContext, InputAutomationRobotOSGIServiceVisitor__new_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationRobotServiceConsumer__initFields(this)
	return 0
	return 0
}
func InputAutomationRobotServiceConsumer__new_1(p_bundleContext int64) int64 {
	InputAutomationRobotServiceConsumer__clinit()
	var this int64 = jnew(jcid_InputAutomationRobotServiceConsumer, jsize_InputAutomationRobotServiceConsumer)
	_ = this
	InputAutomationRobotServiceConsumer__init_1(this, p_bundleContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7c714c1fbbe3 int64 = 0

