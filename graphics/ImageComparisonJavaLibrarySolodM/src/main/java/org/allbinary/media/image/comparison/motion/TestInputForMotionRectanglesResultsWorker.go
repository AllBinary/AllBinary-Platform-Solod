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
// jpackage org.allbinary.media.image.comparison.motion
// jclass TestInputForMotionRectanglesResultsWorker extends Object implements MotionRectanglesResultsListener
// jfield TestInputForMotionRectanglesResultsWorker logUtil commonStrings index running motionRectanglesVector
var TestInputForMotionRectanglesResultsWorker__sinit int64 = 0
func TestInputForMotionRectanglesResultsWorker__clinit() int64 {
	if (TestInputForMotionRectanglesResultsWorker__sinit != 0) {
		return 0
	}
	TestInputForMotionRectanglesResultsWorker__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__initFields(this int64) int64 {
	TestInputForMotionRectanglesResultsWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TestInputForMotionRectanglesResultsWorker__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TestInputForMotionRectanglesResultsWorker__initFields(this)
	TestInputForMotionRectanglesResultsWorker__uset_motionRectanglesVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__new_0() int64 {
	TestInputForMotionRectanglesResultsWorker__clinit()
	var this int64 = jnew(jcid_TestInputForMotionRectanglesResultsWorker, jsize_TestInputForMotionRectanglesResultsWorker)
	_ = this
	TestInputForMotionRectanglesResultsWorker__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_getMotionRectanglesVector_0(this int64) int64 {
	return TestInputForMotionRectanglesResultsWorker__uget_motionRectanglesVector(this)
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_onMotionRectanglesImageComparisonResultsEvent_1__pO(this int64, p_motionRectanglesImageComparisonResultsEvent int64) int64 {
	var l_motionRectanglesImageComparisonResultsEvent int64 = p_motionRectanglesImageComparisonResultsEvent
	_ = l_motionRectanglesImageComparisonResultsEvent
	jm_add_1__hU(jm_getMotionRectanglesVector_0(this), jm_getMotionRectangles_0(l_motionRectanglesImageComparisonResultsEvent))
	if (jexc != 0) {
		return 0
	}
	jm_run_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_onEvent_1__pO(this int64, p_allBinaryEventObject int64) int64 {
	var l_allBinaryEventObject int64 = p_allBinaryEventObject
	_ = l_allBinaryEventObject
	jm_onMotionRectanglesImageComparisonResultsEvent_1__hO(this, l_allBinaryEventObject)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_isRunning_0(this int64) int64 {
	return TestInputForMotionRectanglesResultsWorker__uget_running(this)
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_setRunning_1__pZ(this int64, p_running int64) int64 {
	var l_running int64 = p_running
	_ = l_running
	TestInputForMotionRectanglesResultsWorker__uset_running(this, l_running)
	return 0
	return 0
}
func TestInputForMotionRectanglesResultsWorker__m_run_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(TestInputForMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_START(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_setRunning_1__hZ(this, 1)
		if (jexc != 0) {
			break
		}
		var l_timeHelper int64 = TimeDelayHelper__new_1(1000)
		_ = l_timeHelper
		if (jexc != 0) {
			break
		}
		jm_setStartTimeTNT_0(l_timeHelper)
		if (jexc != 0) {
			break
		}
		var l_motionRectangles int64 = jm_get_1__hI(jm_getMotionRectanglesVector_0(this), 0)
		_ = l_motionRectangles
		if (jexc != 0) {
			break
		}
		var l_motionRectangleVector int64 = jm_getVector_0(l_motionRectangles)
		_ = l_motionRectangleVector
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_size_0(l_motionRectangleVector) > 0))) {
			var l_rectangle int64 = jm_get_1__hI(l_motionRectangleVector, 0)
			_ = l_rectangle
			if (jexc != 0) {
				break
			}
			var l_robotHashtable int64 = jm_get_0(InputRobotFactory__s_getInstance_0())
			_ = l_robotHashtable
			if (jexc != 0) {
				break
			}
			var l_inputTypeNameArray int64 = jm_toArray_0(jm_keySet_0(l_robotHashtable))
			_ = l_inputTypeNameArray
			if (jexc != 0) {
				break
			}
			var l_size int64 = jr_alen(l_inputTypeNameArray)
			_ = l_size
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N72789 bool = true
				_ = jfirst_N72789
				for {
					if (!jfirst_N72789) {
						l_index = ji((l_index + 1))
					}
					jfirst_N72789 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_inputTypeNameString int64 = jr_aget(l_inputTypeNameArray, l_index)
					_ = l_inputTypeNameString
					if (jexc != 0) {
						break
					}
					var l_inputRobotInterface int64 = jm_get_1__hS(l_robotHashtable, l_inputTypeNameString)
					_ = l_inputRobotInterface
					if (jexc != 0) {
						break
					}
					jm_mouseMoveToTarget_1__hO(l_inputRobotInterface, l_rectangle)
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_compareTo_1__hS(jm_getName_0(l_inputRobotInterface), TempInputRobotNames__sget_DX_NAME()) == 0))) {
						jm_mousePress_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON1_MASK())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_mouseRelease_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON1_MASK())
						if (jexc != 0) {
							break
						}
						jm_mousePress_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON2_MASK())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_mouseRelease_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON2_MASK())
						if (jexc != 0) {
							break
						}
						jm_mousePress_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON3_MASK())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_mouseRelease_1__hU(l_inputRobotInterface, InputEvent__sget_BUTTON3_MASK())
						if (jexc != 0) {
							break
						}
						jm_keyPress_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_1())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_keyRelease_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_1())
						if (jexc != 0) {
							break
						}
						jm_keyPress_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_2())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_keyRelease_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_2())
						if (jexc != 0) {
							break
						}
						jm_keyPress_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_3())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_keyRelease_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_3())
						if (jexc != 0) {
							break
						}
						jm_keyPress_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_4())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_keyRelease_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_4())
						if (jexc != 0) {
							break
						}
						jm_keyPress_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_F1())
						if (jexc != 0) {
							break
						}
						Thread__s_sleep_1__hI(300)
						if (jexc != 0) {
							break
						}
						jm_keyRelease_1__hU(l_inputRobotInterface, AwtKeyEvent__sget_VK_F1())
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		TestInputForMotionRectanglesResultsWorker__uset_index(this, jladd(TestInputForMotionRectanglesResultsWorker__uget_index(this), 1))
		jm_remove_1__hO(jm_getMotionRectanglesVector_0(this), l_motionRectangles)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(TestInputForMotionRectanglesResultsWorker__uget_logUtil(this), jr_concat(jgetf_ELAPSED(CommonLabels__s_getInstance_0()), jr_strOfLong(jm_getElapsedTNT_0(l_timeHelper))), this, jgetf_RUN(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(TestInputForMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_END(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(TestInputForMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_EXCEPTION(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(TestInputForMotionRectanglesResultsWorker__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

