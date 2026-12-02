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
// jpackage org.allbinary.input.automation.module.generic
// jclass GenericModuleFactory extends AbstractInputAutomationFactory
var GenericModuleFactory__sinit int64 = 0
var GenericModuleFactory__sv_NAME int64 = 0
func GenericModuleFactory__sget_NAME() int64 {
	GenericModuleFactory__clinit()
	return GenericModuleFactory__sv_NAME
	return 0
}
func GenericModuleFactory__sset_NAME(v int64) int64 {
	GenericModuleFactory__clinit()
	GenericModuleFactory__sv_NAME = v
	return v
	return 0
}
func GenericModuleFactory__clinit() int64 {
	if (GenericModuleFactory__sinit != 0) {
		return 0
	}
	GenericModuleFactory__sinit = 1
	AbstractInputAutomationFactory__clinit()
	GenericModuleFactory__sv_NAME = jr_concat(jr_literal(&jls_ea9193b7c16c, "Generic"), InputAutomationModuleData__sget_MODULE_NAME_END())
	return 0
	return 0
}
func GenericModuleFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func GenericModuleFactory__init_0(this int64) int64 {
	AbstractInputAutomationFactory__init_2(this, GenericModuleFactory__uget_NAME(this), GenericModuleConfigurationJPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	GenericModuleFactory__initFields(this)
	return 0
	return 0
}
func GenericModuleFactory__new_0() int64 {
	GenericModuleFactory__clinit()
	var this int64 = jnew(jcid_GenericModuleFactory, jsize_GenericModuleFactory)
	_ = this
	GenericModuleFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericModuleFactory__m_getInstance_0(this int64) int64 {
	var l_genericProfile int64 = jm_getSelectedGenericProfile_0((jm_getConfigurationJPanel_0(this)))
	_ = l_genericProfile
	if (jexc != 0) {
		return 0
	}
	var l_inputAutomationActionInterface int64 = GenericInputAutomationAction__new_0()
	_ = l_inputAutomationActionInterface
	if (jexc != 0) {
		return 0
	}
	return GenericInputAutomationWorker__new_4(l_inputAutomationActionInterface, l_genericProfile, NoMotionRectangleConstraints__new_0(), NoImageComparatorConstraints__new_0())
	return 0
	return 0
}
var jls_ea9193b7c16c int64 = 0

