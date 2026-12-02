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
// jclass ConstrainedMotionRectanglesResultsCacheSingleton extends Object
// jfield ConstrainedMotionRectanglesResultsCacheSingleton logUtil
var ConstrainedMotionRectanglesResultsCacheSingleton__sinit int64 = 0
var ConstrainedMotionRectanglesResultsCacheSingleton__sv_cacheInterface int64 = 0
func ConstrainedMotionRectanglesResultsCacheSingleton__sget_cacheInterface() int64 {
	ConstrainedMotionRectanglesResultsCacheSingleton__clinit()
	return ConstrainedMotionRectanglesResultsCacheSingleton__sv_cacheInterface
	return 0
}
func ConstrainedMotionRectanglesResultsCacheSingleton__sset_cacheInterface(v int64) int64 {
	ConstrainedMotionRectanglesResultsCacheSingleton__clinit()
	ConstrainedMotionRectanglesResultsCacheSingleton__sv_cacheInterface = v
	return v
	return 0
}
func ConstrainedMotionRectanglesResultsCacheSingleton__clinit() int64 {
	if (ConstrainedMotionRectanglesResultsCacheSingleton__sinit != 0) {
		return 0
	}
	ConstrainedMotionRectanglesResultsCacheSingleton__sinit = 1
	Object__clinit()
	ConstrainedMotionRectanglesResultsCacheSingleton__sv_cacheInterface = 0
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	var l_STATIC_BLOCK int64 = jr_literal(&jls_648edae9c5f3, "Static Block")
	_ = l_STATIC_BLOCK
	var l_instance int64 = jr_literal(&jls_51177597f4b4, "MotionRectanglesResultsCacheSingleton")
	_ = l_instance
	for {
		jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		ConstrainedMotionRectanglesResultsCacheSingleton__sset_cacheInterface(CacheInterfaceFactory__s_getInstance_2__hUU(jgetf_CACHE(CacheTypeFactory__s_getInstance_0()), jgetf_ONE_MINUTE_FIVE_MAX(CachePolicyFactory__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSSS(l_logUtil, jgetf_END(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_instance, l_STATIC_BLOCK, l_e)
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
func ConstrainedMotionRectanglesResultsCacheSingleton__initFields(this int64) int64 {
	ConstrainedMotionRectanglesResultsCacheSingleton__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ConstrainedMotionRectanglesResultsCacheSingleton__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ConstrainedMotionRectanglesResultsCacheSingleton__initFields(this)
	return 0
	return 0
}
func ConstrainedMotionRectanglesResultsCacheSingleton__new_0() int64 {
	ConstrainedMotionRectanglesResultsCacheSingleton__clinit()
	var this int64 = jnew(jcid_ConstrainedMotionRectanglesResultsCacheSingleton, jsize_ConstrainedMotionRectanglesResultsCacheSingleton)
	_ = this
	ConstrainedMotionRectanglesResultsCacheSingleton__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ConstrainedMotionRectanglesResultsCacheSingleton__s_getInstance_0() int64 {
	ConstrainedMotionRectanglesResultsCacheSingleton__clinit()
	return ConstrainedMotionRectanglesResultsCacheSingleton__sget_cacheInterface()
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_51177597f4b4 int64 = 0

