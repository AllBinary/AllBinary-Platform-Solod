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
// jclass AbstractInputAutomationWorker extends Object implements RunnableInterface
// jfield AbstractInputAutomationWorker logUtil commonStrings index running inputAutomationActionInterface captureWorkerInterface imageComparisonWorker motionRectanglesWorker captureThread
var AbstractInputAutomationWorker__sinit int64 = 0
func AbstractInputAutomationWorker__clinit() int64 {
	if (AbstractInputAutomationWorker__sinit != 0) {
		return 0
	}
	AbstractInputAutomationWorker__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbstractInputAutomationWorker__initFields(this int64) int64 {
	AbstractInputAutomationWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbstractInputAutomationWorker__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbstractInputAutomationWorker__init_1(this int64, p_inputAutomationActionInterface int64) int64 {
	var l_inputAutomationActionInterface int64 = p_inputAutomationActionInterface
	_ = l_inputAutomationActionInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbstractInputAutomationWorker__initFields(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__new_1(p_inputAutomationActionInterface int64) int64 {
	AbstractInputAutomationWorker__clinit()
	var this int64 = jnew(jcid_AbstractInputAutomationWorker, jsize_AbstractInputAutomationWorker)
	_ = this
	AbstractInputAutomationWorker__init_1(this, p_inputAutomationActionInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbstractInputAutomationWorker__m_setThread_1__pO(this int64, p_thread int64) int64 {
	var l_thread int64 = p_thread
	_ = l_thread
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_isRunning_0(this int64) int64 {
	return AbstractInputAutomationWorker__uget_running(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_setRunning_1__pZ(this int64, p_running int64) int64 {
	var l_running int64 = p_running
	_ = l_running
	AbstractInputAutomationWorker__uset_running(this, l_running)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_isAnyDataWorkerRunning_0(this int64) int64 {
	if jt(jb((jt(jb((AbstractInputAutomationWorker__uget_captureThread(this) != 0))) && jt((jb((jt(jb((jt(jb((jt(jm_isAlive_0(AbstractInputAutomationWorker__uget_captureThread(this))) || jt(jm_isRunning_0(jm_getCaptureWorker_0(this)))))) || jt(jm_isRunning_0(jm_getMotionRectanglesWorker_0(this)))))) || jt(jm_isRunning_0(jm_getImageComparisonWorker_0(this)))))))))) {
		return 1
	}
	return 0
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_startDataWorkers_0(this int64) int64 {
	if jt(jnot(AbstractInputAutomationWorker__u_isAnyDataWorkerRunning_0(this))) {
		AbstractInputAutomationWorker__uset_captureThread(this, Thread__new_1(jm_getCaptureWorker_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(AbstractInputAutomationWorker__uget_logUtil(this), jr_concat(jr_literal(&jls_9e3e0a69a459, "Starting CaptureWorkers - Need more images - Thread State: "), jm_toString_0(jm_getState_0(AbstractInputAutomationWorker__uget_captureThread(this)))), this, jr_literal(&jls_906120ae52dd, "startCaptureWorkers"))
		if (jexc != 0) {
			return 0
		}
		jm_start_0(AbstractInputAutomationWorker__uget_captureThread(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_waitForDataWorkers_0(this int64) int64 {
	for jt(AbstractInputAutomationWorker__u_isAnyDataWorkerRunning_0(this)) {
		jm_putF_3__hSOS(AbstractInputAutomationWorker__uget_logUtil(this), jr_literal(&jls_e633c133f42a, "Waiting"), this, jgetf_RUN(AbstractInputAutomationWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		Thread__s_sleep_1__hI(250)
		if (jexc != 0) {
			break
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_stopDataWorkers_0(this int64) int64 {
	jm_setRunning_1__hZ(jm_getCaptureWorker_0(this), 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_process_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_run_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(AbstractInputAutomationWorker__uget_logUtil(this), jgetf_START(AbstractInputAutomationWorker__uget_commonStrings(this)), this, jgetf_RUN(AbstractInputAutomationWorker__uget_commonStrings(this)))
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
		for jt(jm_isRunning_0(this)) {
			jm_setStartTimeTNT_0(l_timeHelper)
			if (jexc != 0) {
				break
			}
			jm_process_0(this)
			if (jexc != 0) {
				break
			}
			AbstractInputAutomationWorker__uset_index(this, jladd(AbstractInputAutomationWorker__uget_index(this), 1))
			jm_putF_3__hSOS(AbstractInputAutomationWorker__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jgetf_ELAPSED(CommonLabels__s_getInstance_0()), jr_strOfLong(jm_getElapsedTNT_0(l_timeHelper))), jr_literal(&jls_2831fdce11d9, " Index: ")), jr_strOfLong(AbstractInputAutomationWorker__uget_index(this))), this, jgetf_RUN(AbstractInputAutomationWorker__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_stopDataWorkers_0(this)
		if (jexc != 0) {
			break
		}
		jm_waitForDataWorkers_0(this)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(AbstractInputAutomationWorker__uget_logUtil(this), jgetf_END(AbstractInputAutomationWorker__uget_commonStrings(this)), this, jgetf_RUN(AbstractInputAutomationWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(AbstractInputAutomationWorker__uget_logUtil(this), jgetf_EXCEPTION(AbstractInputAutomationWorker__uget_commonStrings(this)), this, jgetf_RUN(AbstractInputAutomationWorker__uget_commonStrings(this)), l_e)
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
func AbstractInputAutomationWorker__m_getInputAutomationActionInterface_0(this int64) int64 {
	return AbstractInputAutomationWorker__uget_inputAutomationActionInterface(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_setInputAutomationActionInterface_1__pO(this int64, p_inputAutomationActionInterface int64) int64 {
	var l_inputAutomationActionInterface int64 = p_inputAutomationActionInterface
	_ = l_inputAutomationActionInterface
	AbstractInputAutomationWorker__uset_inputAutomationActionInterface(this, l_inputAutomationActionInterface)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_getCaptureWorker_0(this int64) int64 {
	return AbstractInputAutomationWorker__uget_captureWorkerInterface(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_setCaptureWorker_1__pO(this int64, p_captureWorkerInterface int64) int64 {
	var l_captureWorkerInterface int64 = p_captureWorkerInterface
	_ = l_captureWorkerInterface
	AbstractInputAutomationWorker__uset_captureWorkerInterface(this, l_captureWorkerInterface)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_getImageComparisonWorker_0(this int64) int64 {
	return AbstractInputAutomationWorker__uget_imageComparisonWorker(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_setImageComparisonWorker_1__pO(this int64, p_imageComparisonWorker int64) int64 {
	var l_imageComparisonWorker int64 = p_imageComparisonWorker
	_ = l_imageComparisonWorker
	AbstractInputAutomationWorker__uset_imageComparisonWorker(this, l_imageComparisonWorker)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_getMotionRectanglesWorker_0(this int64) int64 {
	return AbstractInputAutomationWorker__uget_motionRectanglesWorker(this)
	return 0
	return 0
}
func AbstractInputAutomationWorker__m_setMotionRectanglesWorker_1__pO(this int64, p_motionRectanglesWorker int64) int64 {
	var l_motionRectanglesWorker int64 = p_motionRectanglesWorker
	_ = l_motionRectanglesWorker
	AbstractInputAutomationWorker__uset_motionRectanglesWorker(this, l_motionRectanglesWorker)
	return 0
	return 0
}
var jls_9e3e0a69a459 int64 = 0
var jls_906120ae52dd int64 = 0
var jls_e633c133f42a int64 = 0
var jls_2831fdce11d9 int64 = 0

