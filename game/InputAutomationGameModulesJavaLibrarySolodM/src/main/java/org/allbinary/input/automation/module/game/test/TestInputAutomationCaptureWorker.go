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
// jclass TestInputAutomationCaptureWorker extends AbstractInputAutomationWorker
// jfield TestInputAutomationCaptureWorker logUtil genericProfileActions MESSAGE PROCESS_DATA_WORKER_RESULTS IMAGE_AVAILABLE_SO_PROCESSING IMAGE_NOT_AVAILABLE
var TestInputAutomationCaptureWorker__sinit int64 = 0
func TestInputAutomationCaptureWorker__clinit() int64 {
	if (TestInputAutomationCaptureWorker__sinit != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__sinit = 1
	AbstractInputAutomationWorker__clinit()
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__initFields(this int64) int64 {
	TestInputAutomationCaptureWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__uset_MESSAGE(this, jr_literal(&jls_1b7aedcf00f6, "GenericInputAutomationCaptureWorker"))
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__uset_PROCESS_DATA_WORKER_RESULTS(this, jr_literal(&jls_5fbc7682b2fb, "processDataWorkerResults"))
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__uset_IMAGE_AVAILABLE_SO_PROCESSING(this, jr_literal(&jls_60e7b0c70860, "Image Available so processing"))
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__uset_IMAGE_NOT_AVAILABLE(this, jr_literal(&jls_49a4139c5432, "Image Not Available"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__init_4(this int64, p_inputAutomationActionInterface int64, p_genericProfileActions int64, p_imageComparatorConstraintsInterface int64, p_motionRectangleConstraintsInterface int64) int64 {
	var l_inputAutomationActionInterface int64 = p_inputAutomationActionInterface
	_ = l_inputAutomationActionInterface
	var l_genericProfileActions int64 = p_genericProfileActions
	_ = l_genericProfileActions
	var l_imageComparatorConstraintsInterface int64 = p_imageComparatorConstraintsInterface
	_ = l_imageComparatorConstraintsInterface
	var l_motionRectangleConstraintsInterface int64 = p_motionRectangleConstraintsInterface
	_ = l_motionRectangleConstraintsInterface
	AbstractInputAutomationWorker__init_1(this, l_inputAutomationActionInterface)
	if (jexc != 0) {
		return 0
	}
	TestInputAutomationCaptureWorker__initFields(this)
	jm_putF_3__hSOS(TestInputAutomationCaptureWorker__uget_logUtil(this), TestInputAutomationCaptureWorker__uget_MESSAGE(this), this, jgetf_CONSTRUCTOR(TestInputAutomationCaptureWorker__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setGenericProfileActions_1__hO(this, l_genericProfileActions)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__new_4(p_inputAutomationActionInterface int64, p_genericProfileActions int64, p_imageComparatorConstraintsInterface int64, p_motionRectangleConstraintsInterface int64) int64 {
	TestInputAutomationCaptureWorker__clinit()
	var this int64 = jnew(jcid_TestInputAutomationCaptureWorker, jsize_TestInputAutomationCaptureWorker)
	_ = this
	TestInputAutomationCaptureWorker__init_4(this, p_inputAutomationActionInterface, p_genericProfileActions, p_imageComparatorConstraintsInterface, p_motionRectangleConstraintsInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TestInputAutomationCaptureWorker__m_processDataWorkerResults_0(this int64) int64 {
	var l_cacheInterface int64 = CapturedBufferedImagesCacheSingleton__s_getInstance_0()
	_ = l_cacheInterface
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(jm_keySet_0(l_cacheInterface)) > 0))) {
		jm_putF_3__hSOS(TestInputAutomationCaptureWorker__uget_logUtil(this), TestInputAutomationCaptureWorker__uget_IMAGE_AVAILABLE_SO_PROCESSING(this), this, TestInputAutomationCaptureWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
		if (jexc != 0) {
			return 0
		}
		var l_anyType int64 = jr_aget(jm_toArray_0(jm_keySet_0(l_cacheInterface)), 0)
		_ = l_anyType
		if (jexc != 0) {
			return 0
		}
		var l_hashMap int64 = jm_getHashMap_0(jm_getGenericProfileActions_0(this))
		_ = l_hashMap
		if (jexc != 0) {
			return 0
		}
		var l_set int64 = jm_keySet_0(l_hashMap)
		_ = l_set
		if (jexc != 0) {
			return 0
		}
		var l_actionNameArray int64 = jm_toArray_0(l_set)
		_ = l_actionNameArray
		if (jexc != 0) {
			return 0
		}
		var l_size int64 = jr_alen(l_actionNameArray)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71987 bool = true
			_ = jfirst_N71987
			for {
				if (!jfirst_N71987) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71987 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_actionNameString int64 = jr_aget(l_actionNameArray, l_index)
				_ = l_actionNameString
				if (jexc != 0) {
					break
				}
				var l_genericProfileAction int64 = jm_get_1__hS(l_hashMap, l_actionNameString)
				_ = l_genericProfileAction
				if (jexc != 0) {
					break
				}
				var l_genericProfileActionScript int64 = jm_getGenericProfileActionScript_0(l_genericProfileAction)
				_ = l_genericProfileActionScript
				if (jexc != 0) {
					break
				}
				var l_vector int64 = jm_getProfileActionConditionInterfaceVector_0(l_genericProfileActionScript)
				_ = l_vector
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		jm_get_1__hO(l_cacheInterface, l_anyType)
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSOS(TestInputAutomationCaptureWorker__uget_logUtil(this), TestInputAutomationCaptureWorker__uget_IMAGE_NOT_AVAILABLE(this), this, TestInputAutomationCaptureWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__m_process_0(this int64) int64 {
	jm_putF_3__hSOS(TestInputAutomationCaptureWorker__uget_logUtil(this), jgetf_START(TestInputAutomationCaptureWorker__uget_commonStrings(this)), this, jgetf_PROCESS(TestInputAutomationCaptureWorker__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_startDataWorkers_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_processDataWorkerResults_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__m_getGenericProfileActions_0(this int64) int64 {
	return TestInputAutomationCaptureWorker__uget_genericProfileActions(this)
	return 0
	return 0
}
func TestInputAutomationCaptureWorker__m_setGenericProfileActions_1__pO(this int64, p_genericProfileActions int64) int64 {
	var l_genericProfileActions int64 = p_genericProfileActions
	_ = l_genericProfileActions
	TestInputAutomationCaptureWorker__uset_genericProfileActions(this, l_genericProfileActions)
	return 0
	return 0
}
var jls_1b7aedcf00f6 int64 = 0
var jls_5fbc7682b2fb int64 = 0
var jls_60e7b0c70860 int64 = 0
var jls_49a4139c5432 int64 = 0

