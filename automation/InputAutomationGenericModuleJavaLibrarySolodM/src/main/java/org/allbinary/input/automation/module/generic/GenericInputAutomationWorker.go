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
// jclass GenericInputAutomationWorker extends AbstractInputAutomationWorker
// jfield GenericInputAutomationWorker logUtil PROCESS_DATA_WORKER_RESULTS lastFrame frame genericProfile
var GenericInputAutomationWorker__sinit int64 = 0
func GenericInputAutomationWorker__clinit() int64 {
	if (GenericInputAutomationWorker__sinit != 0) {
		return 0
	}
	GenericInputAutomationWorker__sinit = 1
	AbstractInputAutomationWorker__clinit()
	return 0
	return 0
}
func GenericInputAutomationWorker__initFields(this int64) int64 {
	GenericInputAutomationWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GenericInputAutomationWorker__uset_PROCESS_DATA_WORKER_RESULTS(this, jr_literal(&jls_5fbc7682b2fb, "processDataWorkerResults"))
	if (jexc != 0) {
		return 0
	}
	GenericInputAutomationWorker__uset_lastFrame(this, Long__new_1(((-1))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericInputAutomationWorker__init_4(this int64, p_inputAutomationActionInterface int64, p_genericProfile int64, p_motionRectangleConstraintsInterface int64, p_imageComparatorConstraintsInterface int64) int64 {
	var l_inputAutomationActionInterface int64 = p_inputAutomationActionInterface
	_ = l_inputAutomationActionInterface
	var l_genericProfile int64 = p_genericProfile
	_ = l_genericProfile
	var l_motionRectangleConstraintsInterface int64 = p_motionRectangleConstraintsInterface
	_ = l_motionRectangleConstraintsInterface
	var l_imageComparatorConstraintsInterface int64 = p_imageComparatorConstraintsInterface
	_ = l_imageComparatorConstraintsInterface
	AbstractInputAutomationWorker__init_1(this, l_inputAutomationActionInterface)
	if (jexc != 0) {
		return 0
	}
	GenericInputAutomationWorker__initFields(this)
	jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jgetf_START(GenericInputAutomationWorker__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(GenericInputAutomationWorker__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setCaptureWorker_1__hU(this, GenericProfileCaptureWorkerFactory__s_getInstance_1__hO(l_genericProfile))
	if (jexc != 0) {
		return 0
	}
	jm_setInputAutomationActionInterface_1__hO(this, l_inputAutomationActionInterface)
	if (jexc != 0) {
		return 0
	}
	jm_setImageComparisonWorker_1__hO(this, ImageComparisonWorker__new_1(l_imageComparatorConstraintsInterface))
	if (jexc != 0) {
		return 0
	}
	jm_setMotionRectanglesWorker_1__hO(this, MotionRectanglesWorker__new_1(l_motionRectangleConstraintsInterface))
	if (jexc != 0) {
		return 0
	}
	jm_setGenericProfile_1__hO(this, l_genericProfile)
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getGenericProfileDataWorkerTypeVector_0(jm_getGenericProfile_0(this))
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70828 bool = true
		_ = jfirst_N70828
		for {
			if (!jfirst_N70828) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70828 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_genericProfileDataWorkerType int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_genericProfileDataWorkerType
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_concat(jr_literal(&jls_4426e2d7dfef, "Adding Listener: "), jr_strOf(l_genericProfileDataWorkerType)), this, jgetf_CONSTRUCTOR(GenericInputAutomationWorker__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_COMPARISON()))) {
				jm_addListenerInterface_1__hU(jm_getCaptureWorker_0(this), jm_getImageComparisonWorker_0(this))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((l_genericProfileDataWorkerType == GenericProfileDataWorkerType__sget_MOTION()))) {
				jm_addListenerInterface_1__hU(jm_getImageComparisonWorker_0(this), jm_getMotionRectanglesWorker_0(this))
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
func GenericInputAutomationWorker__new_4(p_inputAutomationActionInterface int64, p_genericProfile int64, p_motionRectangleConstraintsInterface int64, p_imageComparatorConstraintsInterface int64) int64 {
	GenericInputAutomationWorker__clinit()
	var this int64 = jnew(jcid_GenericInputAutomationWorker, jsize_GenericInputAutomationWorker)
	_ = this
	GenericInputAutomationWorker__init_4(this, p_inputAutomationActionInterface, p_genericProfile, p_motionRectangleConstraintsInterface, p_imageComparatorConstraintsInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericInputAutomationWorker__m_processDataWorkerResults_0(this int64) int64 {
	jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jgetf_START(GenericInputAutomationWorker__uget_commonStrings(this)), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
	if (jexc != 0) {
		return 0
	}
	jm_waitForDataWorkers_0(this)
	if (jexc != 0) {
		return 0
	}
	var l_cacheInterface int64 = CapturedBufferedImagesCacheSingleton__s_getInstance_0()
	_ = l_cacheInterface
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(jm_keySet_0(l_cacheInterface))
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jr_alen(l_keyArray) > 0))) {
		jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_literal(&jls_18d35b56a4d3, "Image Available"), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
		if (jexc != 0) {
			return 0
		}
		jm_setFrame_1__hO(this, jr_aget(l_keyArray, ji((jr_alen(l_keyArray) - 1))))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((GenericInputAutomationWorker__u_getFrame_0(this) > GenericInputAutomationWorker__uget_lastFrame(this)))) {
			jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_concat(jr_literal(&jls_6bef141028d9, "Processing new frame: "), jr_strOf(GenericInputAutomationWorker__u_getFrame_0(this))), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
			if (jexc != 0) {
				return 0
			}
			var l_hashMap int64 = jm_getHashMap_0(jm_getGenericProfileActions_0(jm_getGenericProfile_0(this)))
			_ = l_hashMap
			if (jexc != 0) {
				return 0
			}
			var l_set int64 = jm_keySet_0(l_hashMap)
			_ = l_set
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_e41f139a34e8, "Processing "), jr_strOfLong(jm_size_0(l_set))), jr_literal(&jls_ccc893834000, "Actions")), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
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
				var jfirst_N72095 bool = true
				_ = jfirst_N72095
				for {
					if (!jfirst_N72095) {
						l_index = ji((l_index + 1))
					}
					jfirst_N72095 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_actionNameString int64 = jr_aget(l_actionNameArray, l_index)
					_ = l_actionNameString
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_concat(jr_literal(&jls_9983c9865316, "Processing Action: "), l_actionNameString), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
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
					CaptureWorkerUtil__s_processProfileActionConditions_2__hOO(l_vector, GenericInputAutomationWorker__u_getFrame_0(this))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				return 0
			}
			GenericInputAutomationWorker__uset_lastFrame(this, jm_getFrame_0(this))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jr_literal(&jls_49a4139c5432, "Image Not Available"), this, GenericInputAutomationWorker__uget_PROCESS_DATA_WORKER_RESULTS(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func GenericInputAutomationWorker__m_process_0(this int64) int64 {
	jm_putF_3__hSOS(GenericInputAutomationWorker__uget_logUtil(this), jgetf_START(GenericInputAutomationWorker__uget_commonStrings(this)), this, jgetf_PROCESS(GenericInputAutomationWorker__uget_commonStrings(this)))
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
func GenericInputAutomationWorker__m_getGenericProfile_0(this int64) int64 {
	return GenericInputAutomationWorker__uget_genericProfile(this)
	return 0
	return 0
}
func GenericInputAutomationWorker__m_setGenericProfile_1__pO(this int64, p_genericProfile int64) int64 {
	var l_genericProfile int64 = p_genericProfile
	_ = l_genericProfile
	GenericInputAutomationWorker__uset_genericProfile(this, l_genericProfile)
	return 0
	return 0
}
func GenericInputAutomationWorker__m_getFrame_0(this int64) int64 {
	return GenericInputAutomationWorker__uget_frame(this)
	return 0
	return 0
}
func GenericInputAutomationWorker__m_setFrame_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	GenericInputAutomationWorker__uset_frame(this, l_frame)
	return 0
	return 0
}
var jls_5fbc7682b2fb int64 = 0
var jls_4426e2d7dfef int64 = 0
var jls_18d35b56a4d3 int64 = 0
var jls_6bef141028d9 int64 = 0
var jls_e41f139a34e8 int64 = 0
var jls_ccc893834000 int64 = 0
var jls_9983c9865316 int64 = 0
var jls_49a4139c5432 int64 = 0

