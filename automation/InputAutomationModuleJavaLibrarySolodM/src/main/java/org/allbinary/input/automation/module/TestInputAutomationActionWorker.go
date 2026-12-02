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
// jpackage org.allbinary.input.automation.module
// jclass TestInputAutomationActionWorker extends AbstractInputAutomationWorker
// jfield TestInputAutomationActionWorker logUtil sleep
var TestInputAutomationActionWorker__sinit int64 = 0
func TestInputAutomationActionWorker__clinit() int64 {
	if (TestInputAutomationActionWorker__sinit != 0) {
		return 0
	}
	TestInputAutomationActionWorker__sinit = 1
	AbstractInputAutomationWorker__clinit()
	return 0
	return 0
}
func TestInputAutomationActionWorker__initFields(this int64) int64 {
	TestInputAutomationActionWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputAutomationActionWorker__init_4(this int64, p_sleep int64, p_inputAutomationActionInterface int64, p_imageComparatorConstraintsInterface int64, p_motionRectangleConstraintsInterface int64) int64 {
	var l_sleep int64 = p_sleep
	_ = l_sleep
	var l_inputAutomationActionInterface int64 = p_inputAutomationActionInterface
	_ = l_inputAutomationActionInterface
	var l_imageComparatorConstraintsInterface int64 = p_imageComparatorConstraintsInterface
	_ = l_imageComparatorConstraintsInterface
	var l_motionRectangleConstraintsInterface int64 = p_motionRectangleConstraintsInterface
	_ = l_motionRectangleConstraintsInterface
	AbstractInputAutomationWorker__init_1(this, l_inputAutomationActionInterface)
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationActionWorker__initFields(this)
	jm_putF_3__hSOS(TestInputAutomationActionWorker__uget_logUtil(this), jr_literal(&jls_3ae72c5eec85, "BasicTestAttackWorder"), this, jgetf_CONSTRUCTOR(TestInputAutomationActionWorker__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationActionWorker__uset_sleep(this, l_sleep)
	return 0
	return 0
}
func TestInputAutomationActionWorker__new_4(p_sleep int64, p_inputAutomationActionInterface int64, p_imageComparatorConstraintsInterface int64, p_motionRectangleConstraintsInterface int64) int64 {
	TestInputAutomationActionWorker__clinit()
	var this int64 = jnew(jcid_TestInputAutomationActionWorker, jsize_TestInputAutomationActionWorker)
	_ = this
	TestInputAutomationActionWorker__init_4(this, p_sleep, p_inputAutomationActionInterface, p_imageComparatorConstraintsInterface, p_motionRectangleConstraintsInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TestInputAutomationActionWorker__m_processBetweenWorkers_0(this int64) int64 {
	Thread__s_sleep_1__hI(2000)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputAutomationActionWorker__m_process_0(this int64) int64 {
	jm_putF_3__hSOS(TestInputAutomationActionWorker__uget_logUtil(this), jgetf_START(TestInputAutomationActionWorker__uget_commonStrings(this)), this, jgetf_PROCESS(TestInputAutomationActionWorker__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_hashtable int64 = jm_get_0(InputRobotFactory__s_getInstance_0())
	_ = l_hashtable
	if (jexc != 0) {
		return 0
	}
	var l_set int64 = jm_keySet_0(l_hashtable)
	_ = l_set
	if (jexc != 0) {
		return 0
	}
	var l_inputTypeNameArray int64 = jm_toArray_0(l_set)
	_ = l_inputTypeNameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_inputTypeNameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71549 bool = true
		_ = jfirst_N71549
		for {
			if (!jfirst_N71549) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71549 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_inputTypeNameString int64 = jr_aget(l_inputTypeNameArray, l_index)
			_ = l_inputTypeNameString
			if (jexc != 0) {
				break
			}
			var l_robot int64 = jm_get_1__hS(l_hashtable, l_inputTypeNameString)
			_ = l_robot
			if (jexc != 0) {
				break
			}
			if jt(jb((TestInputAutomationActionWorker__uget_sleep(this) > 0))) {
				Thread__s_sleep_1__hI(TestInputAutomationActionWorker__uget_sleep(this))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_3ae72c5eec85 int64 = 0

