//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.thread
// jclass ConcurrentImageLoadingProcessor extends BaseImageLoadingProcessor
// jfield ConcurrentImageLoadingProcessor logUtil runnable
var ConcurrentImageLoadingProcessor__sinit int64 = 0
func ConcurrentImageLoadingProcessor__clinit() int64 {
	if (ConcurrentImageLoadingProcessor__sinit != 0) {
		return 0
	}
	ConcurrentImageLoadingProcessor__sinit = 1
	BaseImageLoadingProcessor__clinit()
	return 0
	return 0
}
func ConcurrentImageLoadingProcessor__initFields(this int64) int64 {
	ConcurrentImageLoadingProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConcurrentImageLoadingProcessor__init_1(this int64, p_imageCache int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	BaseImageLoadingProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ConcurrentImageLoadingProcessor__initFields(this)
	ConcurrentImageLoadingProcessor__uset_runnable(this, ImageCacheRunnable__new_2(this, l_imageCache))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConcurrentImageLoadingProcessor__new_1(p_imageCache int64) int64 {
	ConcurrentImageLoadingProcessor__clinit()
	var this int64 = jnew(jcid_ConcurrentImageLoadingProcessor, jsize_ConcurrentImageLoadingProcessor)
	_ = this
	ConcurrentImageLoadingProcessor__init_1(this, p_imageCache)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConcurrentImageLoadingProcessor__m_runTask_0(this int64) int64 {
	if jt(jnot(jm_isRunning_0(ConcurrentImageLoadingProcessor__uget_runnable(this)))) {
		jm_runTask_1__hO(ImageThreadPool__s_getInstance_0(), ConcurrentImageLoadingProcessor__uget_runnable(this))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
// jclass ImageCacheRunnable extends BaseImageLoadingProcessor
// jfield ImageCacheRunnable jouter imageCache
// jouter ImageCacheRunnable ConcurrentImageLoadingProcessor
var ImageCacheRunnable__sinit int64 = 0
func ImageCacheRunnable__clinit() int64 {
	if (ImageCacheRunnable__sinit != 0) {
		return 0
	}
	ImageCacheRunnable__sinit = 1
	BaseImageLoadingProcessor__clinit()
	return 0
	return 0
}
func ImageCacheRunnable__initFields(this int64) int64 {
	return 0
	return 0
}
func ConcurrentImageLoadingProcessor__init_1(this int64, p_imageCache int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	BaseImageLoadingProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ConcurrentImageLoadingProcessor__initFields(this)
	ConcurrentImageLoadingProcessor__uset_imageCache(this, l_imageCache)
	return 0
	return 0
}
func ConcurrentImageLoadingProcessor__new_1(p_imageCache int64) int64 {
	ConcurrentImageLoadingProcessor__clinit()
	var this int64 = jnew(jcid_ConcurrentImageLoadingProcessor, jsize_ConcurrentImageLoadingProcessor)
	_ = this
	ConcurrentImageLoadingProcessor__init_1(this, p_imageCache)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConcurrentImageLoadingProcessor__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		jm_setRunning_1__hZ(this, 1)
		if (jexc != 0) {
			break
		}
		jm_waitForLoadNow_0(ConcurrentImageLoadingProcessor__uget_imageCache(this))
		if (jexc != 0) {
			break
		}
		jm_loadImages_0(ConcurrentImageLoadingProcessor__uget_imageCache(this))
		if (jexc != 0) {
			break
		}
		jm_loadRemainingAnimations_0(ConcurrentImageLoadingProcessor__uget_imageCache(this))
		if (jexc != 0) {
			break
		}
		jm_setRunning_1__hZ(this, 0)
		if (jexc != 0) {
			break
		}
		var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
		_ = l_progressCanvas
		if (jexc != 0) {
			break
		}
		if jt(jnot(jgetf_inProgress(l_progressCanvas))) {
			jm_endFromInitialLazyLoadingComplete_0(l_progressCanvas)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_setRunning_1__hZ(this, 0)
		if (jexc != 0) {
			return 0
		}
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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

