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
// jpackage org.allbinary.media.image
// jclass ImageWaitCompleteUtil extends ImageCompleteUtil
// jfield ImageWaitCompleteUtil logUtil timeDelayHelper allTimeDelayHelper
var ImageWaitCompleteUtil__sinit int64 = 0
func ImageWaitCompleteUtil__clinit() int64 {
	if (ImageWaitCompleteUtil__sinit != 0) {
		return 0
	}
	ImageWaitCompleteUtil__sinit = 1
	ImageCompleteUtil__clinit()
	return 0
	return 0
}
func ImageWaitCompleteUtil__initFields(this int64) int64 {
	ImageWaitCompleteUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageWaitCompleteUtil__uset_timeDelayHelper(this, TimeDelayHelper__new_1(18000))
	if (jexc != 0) {
		return 0
	}
	ImageWaitCompleteUtil__uset_allTimeDelayHelper(this, TimeDelayHelper__new_1(120000))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageWaitCompleteUtil__init_0(this int64) int64 {
	ImageCompleteUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageWaitCompleteUtil__initFields(this)
	return 0
	return 0
}
func ImageWaitCompleteUtil__new_0() int64 {
	ImageWaitCompleteUtil__clinit()
	var this int64 = jnew(jcid_ImageWaitCompleteUtil, jsize_ImageWaitCompleteUtil)
	_ = this
	ImageWaitCompleteUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageWaitCompleteUtil__m_waitForImage_2__pOS(this int64, p_image int64, p_name int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_name int64 = p_name
	_ = l_name
	jm_setStartTimeTNT_0(ImageWaitCompleteUtil__uget_timeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	jm_waitForATime_3__hOSO(this, l_image, l_name, ImageWaitCompleteUtil__uget_timeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageWaitCompleteUtil__m_handleTimeout_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	if jt(jm_isTimeTNT_0(ImageWaitCompleteUtil__uget_timeDelayHelper(this))) {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_1bef7275a1b6, "isReady: Timeout Waiting or GameHtmlHasLoadedResourcesProcessor does not have this Image: "), l_name)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ImageWaitCompleteUtil__m_waitForATime_3__pOSO(this int64, p_image int64, p_name int64, p_timeDelayHelper int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_name int64 = p_name
	_ = l_name
	var l_timeDelayHelper int64 = p_timeDelayHelper
	_ = l_timeDelayHelper
	var l_playnImage int64 = l_image
	_ = l_playnImage
	var l_playnCoreImage int64 = jm_getImage_0(l_playnImage)
	_ = l_playnCoreImage
	if (jexc != 0) {
		return 0
	}
	for jt(jb((jt(jnot(jm_isReady_0(l_playnCoreImage))) || jt(jb((jladd(jm_width_0(l_playnCoreImage), jm_height_0(l_playnCoreImage)) <= 0)))))) {
		if jt(jm_isTimeTNT_0(l_timeDelayHelper)) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_20d2c775b148, "waitFor: Timeout Waiting or GameHtmlHasLoadedResourcesProcessor does not have this Image: "), l_name)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isReady_0(l_image))) {
		jm_init_1__hU(l_image, jm_getImage_0(l_image))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ImageWaitCompleteUtil__m_waitForAll_0(this int64) int64 {
	jm_setStartTimeTNT_0(ImageWaitCompleteUtil__uget_allTimeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	var l_hashtable int64 = jm_getHashtableP_0(GameFeatureImageCacheFactory__s_getInstance_0())
	_ = l_hashtable
	if (jexc != 0) {
		return 0
	}
	var l_objectArray int64 = jm_getKeysAsArray_1__hO(HashtableUtil__s_getInstance_0(), l_hashtable)
	_ = l_objectArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_objectArray)
	_ = l_size
	PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_0d335b9bd4a4, "Image Total: "), jr_strOfLong(l_size)), this, jr_literal(&jls_6d8e68d88a3d, "waitForAll"))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73918 bool = true
		_ = jfirst_N73918
		for {
			if (!jfirst_N73918) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73918 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_waitForATime_3__hOOO(this, jm_get_1__hO(l_hashtable, jr_aget(l_objectArray, l_index)), jr_aget(l_objectArray, l_index), ImageWaitCompleteUtil__uget_allTimeDelayHelper(this))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_1bef7275a1b6 int64 = 0
var jls_20d2c775b148 int64 = 0
var jls_0d335b9bd4a4 int64 = 0
var jls_6d8e68d88a3d int64 = 0

