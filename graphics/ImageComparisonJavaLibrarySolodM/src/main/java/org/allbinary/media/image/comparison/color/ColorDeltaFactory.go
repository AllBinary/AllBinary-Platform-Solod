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
// jpackage org.allbinary.media.image.comparison.color
// jclass ColorDeltaFactory extends Object
// jfield ColorDeltaFactory logUtil
var ColorDeltaFactory__sinit int64 = 0
var ColorDeltaFactory__sv_cacheInterface int64 = 0
func ColorDeltaFactory__sget_cacheInterface() int64 {
	ColorDeltaFactory__clinit()
	return ColorDeltaFactory__sv_cacheInterface
	return 0
}
func ColorDeltaFactory__sset_cacheInterface(v int64) int64 {
	ColorDeltaFactory__clinit()
	ColorDeltaFactory__sv_cacheInterface = v
	return v
	return 0
}
func ColorDeltaFactory__clinit() int64 {
	if (ColorDeltaFactory__sinit != 0) {
		return 0
	}
	ColorDeltaFactory__sinit = 1
	Object__clinit()
	ColorDeltaFactory__sv_cacheInterface = 0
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
	var l_instance int64 = jr_literal(&jls_727ffe151edd, "ColorDeltaFactory")
	_ = l_instance
	for {
		jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		ColorDeltaFactory__sset_cacheInterface(CacheInterfaceFactory__s_getInstance_2__hUU(jgetf_CACHE(CacheTypeFactory__s_getInstance_0()), jgetf_THIRTY_MINUTES_TEN_THOUSAND_MAX(CachePolicyFactory__s_getInstance_0())))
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
func ColorDeltaFactory__initFields(this int64) int64 {
	ColorDeltaFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ColorDeltaFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ColorDeltaFactory__initFields(this)
	return 0
	return 0
}
func ColorDeltaFactory__new_0() int64 {
	ColorDeltaFactory__clinit()
	var this int64 = jnew(jcid_ColorDeltaFactory, jsize_ColorDeltaFactory)
	_ = this
	ColorDeltaFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ColorDeltaFactory__s_getInstance_2__pII(p_rgb1 int64, p_rgb2 int64) int64 {
	ColorDeltaFactory__clinit()
	var l_rgb1 int64 = p_rgb1
	_ = l_rgb1
	var l_rgb2 int64 = p_rgb2
	_ = l_rgb2
	var l_colorDelta int64 = jm_get_1__hU(ColorDeltaFactory__sget_cacheInterface(), ColorDelta__s_getKey_2__hII(l_rgb1, l_rgb2))
	_ = l_colorDelta
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_colorDelta == 0))) {
		l_colorDelta = ColorDelta__new_2(l_rgb1, l_rgb2)
		if (jexc != 0) {
			return 0
		}
	}
	return l_colorDelta
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_727ffe151edd int64 = 0

