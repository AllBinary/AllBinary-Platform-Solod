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
// jclass KeyboardInputAutomationProcessor extends Object
var KeyboardInputAutomationProcessor__sinit int64 = 0
func KeyboardInputAutomationProcessor__clinit() int64 {
	if (KeyboardInputAutomationProcessor__sinit != 0) {
		return 0
	}
	KeyboardInputAutomationProcessor__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func KeyboardInputAutomationProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardInputAutomationProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardInputAutomationProcessor__initFields(this)
	return 0
	return 0
}
func KeyboardInputAutomationProcessor__new_0() int64 {
	KeyboardInputAutomationProcessor__clinit()
	var this int64 = jnew(jcid_KeyboardInputAutomationProcessor, jsize_KeyboardInputAutomationProcessor)
	_ = this
	KeyboardInputAutomationProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardInputAutomationProcessor__s_process_1__pO(p_keyActionScriptInputInterface int64) int64 {
	KeyboardInputAutomationProcessor__clinit()
	var l_keyActionScriptInputInterface int64 = p_keyActionScriptInputInterface
	_ = l_keyActionScriptInputInterface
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
	jm_putF_3__hSSS(l_logUtil, jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), jm_toString_0(l_keyActionScriptInputInterface)), jr_literal(&jls_980325dd1f1a, "KeyInputAutomationProcessor"), jgetf_PROCESS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_inputRobotInterface int64 = jm_getInputRobotInterface_0(l_keyActionScriptInputInterface)
	_ = l_inputRobotInterface
	if (jexc != 0) {
		return 0
	}
	var l_integer int64 = jm_getKeyArray_0(l_keyActionScriptInputInterface)
	_ = l_integer
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getDelayBetweenKeys_0(l_keyActionScriptInputInterface) == 0))) {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70549 bool = true
			_ = jfirst_N70549
			for {
				if (!jfirst_N70549) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70549 = false
				if (!jt(jb((l_index < jr_alen(jm_getKeyArray_0(l_keyActionScriptInputInterface)))))) {
					break
				}
				if jt(jm_isPress_0(l_keyActionScriptInputInterface)) {
					jm_keyPress_1__hO(l_inputRobotInterface, jr_aget(l_integer, l_index))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		Thread__s_sleep_1__hU(jm_getTime_0(l_keyActionScriptInputInterface))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = ji((jr_alen(jm_getKeyArray_0(l_keyActionScriptInputInterface)) - 1))
			_ = l_index
			var jfirst_N70748 bool = true
			_ = jfirst_N70748
			for {
				if (!jfirst_N70748) {
					l_index = ji((l_index - 1))
				}
				jfirst_N70748 = false
				if (!jt(jb((l_index >= 0)))) {
					break
				}
				if jt(jm_isRelease_0(l_keyActionScriptInputInterface)) {
					jm_keyRelease_1__hO(l_inputRobotInterface, jr_aget(l_integer, l_index))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70090 bool = true
			_ = jfirst_N70090
			for {
				if (!jfirst_N70090) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70090 = false
				if (!jt(jb((l_index < jr_alen(jm_getKeyArray_0(l_keyActionScriptInputInterface)))))) {
					break
				}
				if jt(jm_isPress_0(l_keyActionScriptInputInterface)) {
					jm_keyPress_1__hO(l_inputRobotInterface, jr_aget(l_integer, l_index))
					if (jexc != 0) {
						break
					}
				}
				Thread__s_sleep_1__hU(jm_getTime_0(l_keyActionScriptInputInterface))
				if (jexc != 0) {
					break
				}
				if jt(jm_isRelease_0(l_keyActionScriptInputInterface)) {
					jm_keyRelease_1__hO(l_inputRobotInterface, jr_aget(l_integer, l_index))
					if (jexc != 0) {
						break
					}
				}
				var l_timeHelper int64 = TimeDelayHelper__new_1(jm_getDelayBetweenKeys_0(l_keyActionScriptInputInterface))
				_ = l_timeHelper
				if (jexc != 0) {
					break
				}
				var l_toLong int64 = 0
				_ = l_toLong
				for jt(jb((jt(jnot(jm_isTimeTNT_0(l_timeHelper))) || jt(jb((l_toLong > 6000)))))) {
					l_toLong = ji((l_toLong + 1))
					Thread__s_sleep_1__hI(50)
					if (jexc != 0) {
						break
					}
				}
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_980325dd1f1a int64 = 0

