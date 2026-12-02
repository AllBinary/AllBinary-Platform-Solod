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
// jpackage org.allbinary.input.media.image.capture
// jclass ScreenCaptureImagesWorker extends BasicEventHandler implements CaptureWorkerInterface
// jfield ScreenCaptureImagesWorker logUtil commonStrings running screenScavangerRobot
var ScreenCaptureImagesWorker__sinit int64 = 0
var ScreenCaptureImagesWorker__sv_index int64 = 0
func ScreenCaptureImagesWorker__sget_index() int64 {
	ScreenCaptureImagesWorker__clinit()
	return ScreenCaptureImagesWorker__sv_index
	return 0
}
func ScreenCaptureImagesWorker__sset_index(v int64) int64 {
	ScreenCaptureImagesWorker__clinit()
	ScreenCaptureImagesWorker__sv_index = v
	return v
	return 0
}
func ScreenCaptureImagesWorker__clinit() int64 {
	if (ScreenCaptureImagesWorker__sinit != 0) {
		return 0
	}
	ScreenCaptureImagesWorker__sinit = 1
	BasicEventHandler__clinit()
	return 0
	return 0
}
func ScreenCaptureImagesWorker__initFields(this int64) int64 {
	ScreenCaptureImagesWorker__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ScreenCaptureImagesWorker__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ScreenCaptureImagesWorker__init_0(this int64) int64 {
	BasicEventHandler__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ScreenCaptureImagesWorker__initFields(this)
	ScreenCaptureImagesWorker__uset_screenScavangerRobot(this, ScreenScavangerRobot__new_0())
	if (jexc != 0) {
		return 0
	}
	ScreenCaptureImagesWorker__sset_index(ProcessingFrameIndexFactory__s_next_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ScreenCaptureImagesWorker__new_0() int64 {
	ScreenCaptureImagesWorker__clinit()
	var this int64 = jnew(jcid_ScreenCaptureImagesWorker, jsize_ScreenCaptureImagesWorker)
	_ = this
	ScreenCaptureImagesWorker__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ScreenCaptureImagesWorker__m_isRunning_0(this int64) int64 {
	return ScreenCaptureImagesWorker__uget_running(this)
	return 0
	return 0
}
func ScreenCaptureImagesWorker__m_setRunning_1__pZ(this int64, p_running int64) int64 {
	var l_running int64 = p_running
	_ = l_running
	ScreenCaptureImagesWorker__uset_running(this, l_running)
	return 0
	return 0
}
func ScreenCaptureImagesWorker__m_setThread_1__pO(this int64, p_thread int64) int64 {
	var l_thread int64 = p_thread
	_ = l_thread
	return 0
	return 0
}
func ScreenCaptureImagesWorker__m_run_0(this int64) int64 {
	for {
		jm_putF_3__hSOS(ScreenCaptureImagesWorker__uget_logUtil(this), jgetf_START(ScreenCaptureImagesWorker__uget_commonStrings(this)), this, jgetf_RUN(ScreenCaptureImagesWorker__uget_commonStrings(this)))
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
		for jt(ScreenCaptureImagesWorker__u_isRunning_0(this)) {
			jm_setStartTimeTNT_0(l_timeHelper)
			if (jexc != 0) {
				break
			}
			var l_bufferedImage int64 = jr_aget(jm_getScreenAsBufferedImages_0(ScreenCaptureImagesWorker__uget_screenScavangerRobot(this)), 0)
			_ = l_bufferedImage
			if (jexc != 0) {
				break
			}
			var l_frame int64 = Long__new_1(ScreenCaptureImagesWorker__uget_index(this))
			_ = l_frame
			if (jexc != 0) {
				break
			}
			ScreenCaptureImagesWorker__sset_index(jladd(ScreenCaptureImagesWorker__sget_index(), 1))
			jm_add_1__hO(CapturedBufferedImagesCacheSingleton__s_getInstance_0(), BufferedImageFrameCacheable__new_2(l_bufferedImage, l_frame))
			if (jexc != 0) {
				break
			}
			var l_capturedImageEvent int64 = CapturedImageWorkerResultsEvent__new_3(this, l_frame, l_bufferedImage)
			_ = l_capturedImageEvent
			if (jexc != 0) {
				break
			}
			ScreenCaptureImagesWorker__u_fireEvent_1__hO(this, l_capturedImageEvent)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(ScreenCaptureImagesWorker__uget_logUtil(this), jr_concat(jgetf_ELAPSED(CommonLabels__s_getInstance_0()), jr_strOfLong(jm_getElapsedTNT_0(l_timeHelper))), this, jgetf_RUN(ScreenCaptureImagesWorker__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_setRunning_1__hZ(this, 0)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(ScreenCaptureImagesWorker__uget_logUtil(this), jgetf_END(ScreenCaptureImagesWorker__uget_commonStrings(this)), this, jgetf_RUN(ScreenCaptureImagesWorker__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(ScreenCaptureImagesWorker__uget_logUtil(this), jgetf_EXCEPTION(ScreenCaptureImagesWorker__uget_commonStrings(this)), this, jgetf_RUN(ScreenCaptureImagesWorker__uget_commonStrings(this)), l_e)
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

