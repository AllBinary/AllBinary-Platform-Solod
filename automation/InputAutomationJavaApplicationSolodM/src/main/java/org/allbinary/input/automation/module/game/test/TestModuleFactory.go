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
// jpackage org.allbinary.input.automation.module.game.test
// jclass TestModuleFactory extends AbstractInputAutomationFactory
// jfield TestModuleFactory blankModuleConfigurationJPanel
var TestModuleFactory__sinit int64 = 0
var TestModuleFactory__sv_NAME int64 = 0
func TestModuleFactory__sget_NAME() int64 {
	TestModuleFactory__clinit()
	return TestModuleFactory__sv_NAME
	return 0
}
func TestModuleFactory__sset_NAME(v int64) int64 {
	TestModuleFactory__clinit()
	TestModuleFactory__sv_NAME = v
	return v
	return 0
}
func TestModuleFactory__clinit() int64 {
	if (TestModuleFactory__sinit != 0) {
		return 0
	}
	TestModuleFactory__sinit = 1
	AbstractInputAutomationFactory__clinit()
	TestModuleFactory__sv_NAME = jr_concat(jr_literal(&jls_5177018a117d, "Test New Game"), InputAutomationModuleData__sget_MODULE_NAME_END())
	return 0
	return 0
}
func TestModuleFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func TestModuleFactory__init_0(this int64) int64 {
	AbstractInputAutomationFactory__init_2(this, TestModuleFactory__uget_NAME(this), BlankModuleConfigurationJPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	TestModuleFactory__initFields(this)
	return 0
	return 0
}
func TestModuleFactory__new_0() int64 {
	TestModuleFactory__clinit()
	var this int64 = jnew(jcid_TestModuleFactory, jsize_TestModuleFactory)
	_ = this
	TestModuleFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TestModuleFactory__m_getName_0(this int64) int64 {
	return TestModuleFactory__sget_NAME()
	return 0
	return 0
}
func TestModuleFactory__m_getConfigurationJPanel_0(this int64) int64 {
	return TestModuleFactory__uget_blankModuleConfigurationJPanel(this)
	return 0
	return 0
}
func TestModuleFactory__m_getInstance_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_5177018a117d int64 = 0

