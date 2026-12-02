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
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass MouseInputAutomationProcessor extends Object
var MouseInputAutomationProcessor__sinit int64 = 0
func MouseInputAutomationProcessor__clinit() int64 {
	if (MouseInputAutomationProcessor__sinit != 0) {
		return 0
	}
	MouseInputAutomationProcessor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MouseInputAutomationProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func MouseInputAutomationProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MouseInputAutomationProcessor__initFields(this)
	return 0
	return 0
}
func MouseInputAutomationProcessor__new_0() int64 {
	MouseInputAutomationProcessor__clinit()
	var this int64 = jnew(jcid_MouseInputAutomationProcessor, jsize_MouseInputAutomationProcessor)
	_ = this
	MouseInputAutomationProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MouseInputAutomationProcessor__s_process_1__pO(p_mouseActionScriptInputInterface int64) int64 {
	MouseInputAutomationProcessor__clinit()
	var l_mouseActionScriptInputInterface int64 = p_mouseActionScriptInputInterface
	_ = l_mouseActionScriptInputInterface
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_451785744502, "Start - Processing Mouse Input at: ")), jm_toString_0(jm_getPoint_0(l_mouseActionScriptInputInterface))), jr_literal(&jls_5fdf6a42ece3, " clicks: ")), jm_getButtonClicks_0(l_mouseActionScriptInputInterface))), jr_literal(&jls_d001cb0ea15a, "MouseInputAutomationProcessor"), jgetf_PROCESS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_inputRobotInterface int64 = jm_getInputRobotInterface_0(l_mouseActionScriptInputInterface)
	_ = l_inputRobotInterface
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((jgetf_x(jm_getPoint_0(l_mouseActionScriptInputInterface)) != ((-1))))) && jt(jb((jgetf_y(jm_getPoint_0(l_mouseActionScriptInputInterface)) != ((-1)))))))) {
		jm_mouseMove_1__hU(l_inputRobotInterface, jm_getPoint_0(l_mouseActionScriptInputInterface))
		if (jexc != 0) {
			return 0
		}
	}
	Thread__s_sleep_1__hU(jm_getTime_0(l_mouseActionScriptInputInterface))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getButtonClicks_0(l_mouseActionScriptInputInterface) != 0))) {
		jm_mousePress_1__hI(l_inputRobotInterface, jm_getButtonClicks_0(l_mouseActionScriptInputInterface))
		if (jexc != 0) {
			return 0
		}
		Thread__s_sleep_1__hU(jm_getTime_0(l_mouseActionScriptInputInterface))
		if (jexc != 0) {
			return 0
		}
		jm_mouseRelease_1__hI(l_inputRobotInterface, jm_getButtonClicks_0(l_mouseActionScriptInputInterface))
		if (jexc != 0) {
			return 0
		}
	}
	Thread__s_sleep_1__hU(jm_getTime_0(l_mouseActionScriptInputInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_451785744502 int64 = 0
var jls_5fdf6a42ece3 int64 = 0
var jls_d001cb0ea15a int64 = 0

