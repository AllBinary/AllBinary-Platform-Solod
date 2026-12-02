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
// jpackage org.allbinary.input.automation.osgi
// jclass InputAutomationServiceFactory extends Object implements ServiceFactory
// jfield InputAutomationServiceFactory logUtil commonStrings
var InputAutomationServiceFactory__sinit int64 = 0
var InputAutomationServiceFactory__sv_inputAutomationServiceFactory int64 = 0
func InputAutomationServiceFactory__sget_inputAutomationServiceFactory() int64 {
	InputAutomationServiceFactory__clinit()
	return InputAutomationServiceFactory__sv_inputAutomationServiceFactory
	return 0
}
func InputAutomationServiceFactory__sset_inputAutomationServiceFactory(v int64) int64 {
	InputAutomationServiceFactory__clinit()
	InputAutomationServiceFactory__sv_inputAutomationServiceFactory = v
	return v
	return 0
}
func InputAutomationServiceFactory__clinit() int64 {
	if (InputAutomationServiceFactory__sinit != 0) {
		return 0
	}
	InputAutomationServiceFactory__sinit = 1
	Object__clinit()
	InputAutomationServiceFactory__sv_inputAutomationServiceFactory = InputAutomationServiceFactory__new_0()
	return 0
	return 0
}
func InputAutomationServiceFactory__initFields(this int64) int64 {
	InputAutomationServiceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationServiceFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationServiceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationServiceFactory__initFields(this)
	return 0
	return 0
}
func InputAutomationServiceFactory__new_0() int64 {
	InputAutomationServiceFactory__clinit()
	var this int64 = jnew(jcid_InputAutomationServiceFactory, jsize_InputAutomationServiceFactory)
	_ = this
	InputAutomationServiceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationServiceFactory__s_getInstance_0() int64 {
	InputAutomationServiceFactory__clinit()
	return InputAutomationServiceFactory__sget_inputAutomationServiceFactory()
	return 0
	return 0
}
func InputAutomationServiceFactory__m_getService_2__pOO(this int64, p_bundle int64, p_registration int64) int64 {
	var l_bundle int64 = p_bundle
	_ = l_bundle
	var l_registration int64 = p_registration
	_ = l_registration
	jm_putF_3__hSOS(InputAutomationServiceFactory__uget_logUtil(this), jgetf_START(InputAutomationServiceFactory__uget_commonStrings(this)), this, jr_literal(&jls_8cded694de62, "getService"))
	if (jexc != 0) {
		return 0
	}
	return InputAutomationJFrame__s_getInstance_0()
	return 0
	return 0
}
func InputAutomationServiceFactory__m_ungetService_3__pOOO(this int64, p_bundle int64, p_registration int64, p_service int64) int64 {
	var l_bundle int64 = p_bundle
	_ = l_bundle
	var l_registration int64 = p_registration
	_ = l_registration
	var l_service int64 = p_service
	_ = l_service
	return 0
	return 0
}
var jls_8cded694de62 int64 = 0

