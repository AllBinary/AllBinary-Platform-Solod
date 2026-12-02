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
// jclass SaveMotionRectanglesResultsWorker extends Object implements MotionRectanglesResultsListener
// jfield SaveMotionRectanglesResultsWorker logUtil commonStrings running motionRectanglesVector
var SaveMotionRectanglesResultsWorker__sinit int64 = 0
func SaveMotionRectanglesResultsWorker__clinit() int64 {
	if (SaveMotionRectanglesResultsWorker__sinit != 0) {
		return 0
	}
	SaveMotionRectanglesResultsWorker__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__initFields(this int64) int64 {
	SaveMotionRectanglesResultsWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SaveMotionRectanglesResultsWorker__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	SaveMotionRectanglesResultsWorker__initFields(this)
	SaveMotionRectanglesResultsWorker__uset_motionRectanglesVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__new_0() int64 {
	SaveMotionRectanglesResultsWorker__clinit()
	var this int64 = jnew(jcid_SaveMotionRectanglesResultsWorker, jsize_SaveMotionRectanglesResultsWorker)
	_ = this
	SaveMotionRectanglesResultsWorker__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SaveMotionRectanglesResultsWorker__m_getMotionRectanglesVector_0(this int64) int64 {
	return SaveMotionRectanglesResultsWorker__uget_motionRectanglesVector(this)
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__m_onMotionRectanglesImageComparisonResultsEvent_1__pO(this int64, p_motionRectanglesResultsEvent int64) int64 {
	var l_motionRectanglesResultsEvent int64 = p_motionRectanglesResultsEvent
	_ = l_motionRectanglesResultsEvent
	jm_add_1__hO(jm_getMotionRectanglesVector_0(this), l_motionRectanglesResultsEvent)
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
func SaveMotionRectanglesResultsWorker__m_onEvent_1__pO(this int64, p_allBinaryEventObject int64) int64 {
	var l_allBinaryEventObject int64 = p_allBinaryEventObject
	_ = l_allBinaryEventObject
	jm_onMotionRectanglesImageComparisonResultsEvent_1__hO(this, l_allBinaryEventObject)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__m_isRunning_0(this int64) int64 {
	return SaveMotionRectanglesResultsWorker__uget_running(this)
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__m_setRunning_1__pZ(this int64, p_running int64) int64 {
	var l_running int64 = p_running
	_ = l_running
	SaveMotionRectanglesResultsWorker__uset_running(this, l_running)
	return 0
	return 0
}
func SaveMotionRectanglesResultsWorker__m_run_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(SaveMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_START(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)))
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
		var l_motionRectanglesResultsEvent int64 = jm_get_1__hI(jm_getMotionRectanglesVector_0(this), 0)
		_ = l_motionRectanglesResultsEvent
		if (jexc != 0) {
			break
		}
		var l_motionRectangles int64 = jm_getMotionRectangles_0(l_motionRectanglesResultsEvent)
		_ = l_motionRectangles
		if (jexc != 0) {
			break
		}
		jm_save_2__hOU(MotionRectanglesImageInputOutput__new_0(), l_motionRectangles, jm_getFrame_0(l_motionRectanglesResultsEvent))
		if (jexc != 0) {
			break
		}
		jm_remove_1__hO(jm_getMotionRectanglesVector_0(this), l_motionRectangles)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(SaveMotionRectanglesResultsWorker__uget_logUtil(this), jr_concat(jgetf_ELAPSED(CommonLabels__s_getInstance_0()), jr_strOfLong(jm_getElapsedTNT_0(l_timeHelper))), this, jgetf_RUN(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(SaveMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_END(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(SaveMotionRectanglesResultsWorker__uget_logUtil(this), jgetf_EXCEPTION(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)), this, jgetf_RUN(SaveMotionRectanglesResultsWorker__uget_commonStrings(this)), l_e)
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

