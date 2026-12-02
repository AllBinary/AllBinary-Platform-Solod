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
// jpackage org.allbinary.media.image
// jclass ImageCompleteUtil extends Object
// jfield ImageCompleteUtil timeDelayHelper allTimeDelayHelper
var ImageCompleteUtil__sinit int64 = 0
var ImageCompleteUtil__sv_instance int64 = 0
func ImageCompleteUtil__sget_instance() int64 {
	ImageCompleteUtil__clinit()
	return ImageCompleteUtil__sv_instance
	return 0
}
func ImageCompleteUtil__sset_instance(v int64) int64 {
	ImageCompleteUtil__clinit()
	ImageCompleteUtil__sv_instance = v
	return v
	return 0
}
func ImageCompleteUtil__clinit() int64 {
	if (ImageCompleteUtil__sinit != 0) {
		return 0
	}
	ImageCompleteUtil__sinit = 1
	Object__clinit()
	ImageCompleteUtil__sv_instance = ImageCompleteUtil__new_0()
	return 0
	return 0
}
func ImageCompleteUtil__initFields(this int64) int64 {
	ImageCompleteUtil__uset_timeDelayHelper(this, TimeDelayHelper__new_1(18000))
	if (jexc != 0) {
		return 0
	}
	ImageCompleteUtil__uset_allTimeDelayHelper(this, TimeDelayHelper__new_1(120000))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageCompleteUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImageCompleteUtil__initFields(this)
	return 0
}
func ImageCompleteUtil__new_0() int64 {
	ImageCompleteUtil__clinit()
	var this int64 = jnew(jcid_ImageCompleteUtil, jsize_ImageCompleteUtil)
	_ = this
	ImageCompleteUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageCompleteUtil__s_getInstance_0() int64 {
	ImageCompleteUtil__clinit()
	return ImageCompleteUtil__sget_instance()
	return 0
	return 0
}
func ImageCompleteUtil__m_waitForImage_2__pOS(this int64, p_image int64, p_name int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_name int64 = p_name
	_ = l_name
	jm_setStartTime_0(ImageCompleteUtil__uget_timeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	jm_waitForATime_3__hOSO(this, l_image, l_name, ImageCompleteUtil__uget_timeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageCompleteUtil__m_isReady_3__pOSO(this int64, p_image int64, p_name int64, p_timeDelayHelper int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_name int64 = p_name
	_ = l_name
	var l_timeDelayHelper int64 = p_timeDelayHelper
	_ = l_timeDelayHelper
	var l_playnImage int64 = l_image
	_ = l_playnImage
	if jt(jb((jt(jnot(jm_isReady_0(jm_getImage_0(l_playnImage)))) && jt(jb((jladd(jm_width_0(jm_getImage_0(l_playnImage)), jm_height_0(jm_getImage_0(l_playnImage))) == 0)))))) {
		if jt(jm_isTime_0(l_timeDelayHelper)) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_1bef7275a1b6, "isReady: Timeout Waiting or GameHtmlHasLoadedResourcesProcessor does not have this Image: "), l_name)))
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	return 1
	return 0
	return 0
}
func ImageCompleteUtil__m_waitForATime_3__pOSO(this int64, p_image int64, p_name int64, p_timeDelayHelper int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_name int64 = p_name
	_ = l_name
	var l_timeDelayHelper int64 = p_timeDelayHelper
	_ = l_timeDelayHelper
	var l_playnImage int64 = l_image
	_ = l_playnImage
	for jt(jb((jt(jnot(jm_isReady_0(jm_getImage_0(l_playnImage)))) && jt(jb((jladd(jm_width_0(jm_getImage_0(l_playnImage)), jm_height_0(jm_getImage_0(l_playnImage))) == 0)))))) {
		if jt(jm_isTime_0(l_timeDelayHelper)) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_20d2c775b148, "waitFor: Timeout Waiting or GameHtmlHasLoadedResourcesProcessor does not have this Image: "), l_name)))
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
func ImageCompleteUtil__m_waitForAll_0(this int64) int64 {
	jm_setStartTime_0(ImageCompleteUtil__uget_allTimeDelayHelper(this))
	if (jexc != 0) {
		return 0
	}
	var l_hashtable int64 = jm_getHashtable_0(GameFeatureImageCacheFactory__s_getInstance_0())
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
	PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_c7a49893d174, "Total: "), jr_strOfLong(l_size)), this, jr_literal(&jls_6d8e68d88a3d, "waitForAll"))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72891 bool = true
		_ = jfirst_N72891
		for {
			if (!jfirst_N72891) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72891 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_waitForATime_3__hOOO(this, jm_get_1__hO(l_hashtable, jr_aget(l_objectArray, l_index)), jr_aget(l_objectArray, l_index), ImageCompleteUtil__uget_allTimeDelayHelper(this))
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
var jls_c7a49893d174 int64 = 0
var jls_6d8e68d88a3d int64 = 0

