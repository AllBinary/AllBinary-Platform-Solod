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
// jpackage org.allbinary.media.image.comparison.pixel
// jclass PixelDeltaFactory extends Object
// jfield PixelDeltaFactory logUtil
var PixelDeltaFactory__sinit int64 = 0
var PixelDeltaFactory__sv_cacheInterface int64 = 0
func PixelDeltaFactory__sget_cacheInterface() int64 {
	PixelDeltaFactory__clinit()
	return PixelDeltaFactory__sv_cacheInterface
	return 0
}
func PixelDeltaFactory__sset_cacheInterface(v int64) int64 {
	PixelDeltaFactory__clinit()
	PixelDeltaFactory__sv_cacheInterface = v
	return v
	return 0
}
func PixelDeltaFactory__clinit() int64 {
	if (PixelDeltaFactory__sinit != 0) {
		return 0
	}
	PixelDeltaFactory__sinit = 1
	Object__clinit()
	PixelDeltaFactory__sv_cacheInterface = 0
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
	var l_instance int64 = jr_literal(&jls_a8c4ec363068, "PixelDeltaFactory")
	_ = l_instance
	for {
		jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), l_instance, l_STATIC_BLOCK)
		if (jexc != 0) {
			break
		}
		PixelDeltaFactory__sset_cacheInterface(CacheInterfaceFactory__s_getInstance_2__hUU(jgetf_CACHE(CacheTypeFactory__s_getInstance_0()), jgetf_THIRTY_MINUTES_TEN_THOUSAND_MAX(CachePolicyFactory__s_getInstance_0())))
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
func PixelDeltaFactory__initFields(this int64) int64 {
	PixelDeltaFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PixelDeltaFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PixelDeltaFactory__initFields(this)
	return 0
	return 0
}
func PixelDeltaFactory__new_0() int64 {
	PixelDeltaFactory__clinit()
	var this int64 = jnew(jcid_PixelDeltaFactory, jsize_PixelDeltaFactory)
	_ = this
	PixelDeltaFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PixelDeltaFactory__s_getInstance_4__pIIII(p_x int64, p_y int64, p_rgb1 int64, p_rgb2 int64) int64 {
	PixelDeltaFactory__clinit()
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	var l_rgb1 int64 = p_rgb1
	_ = l_rgb1
	var l_rgb2 int64 = p_rgb2
	_ = l_rgb2
	var l_point int64 = jm_createXY_2__hII(PointFactory__s_getInstance_0(), l_x, l_y)
	_ = l_point
	if (jexc != 0) {
		return 0
	}
	var l_colorDelta int64 = ColorDeltaFactory__s_getInstance_2__hII(l_rgb1, l_rgb2)
	_ = l_colorDelta
	if (jexc != 0) {
		return 0
	}
	var l_pixelDelta int64 = jm_get_1__hU(PixelDeltaFactory__sget_cacheInterface(), PixelDelta__s_getKey_2__hOO(l_point, l_colorDelta))
	_ = l_pixelDelta
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_pixelDelta == 0))) {
		l_pixelDelta = PixelDelta__new_2(l_point, l_colorDelta)
		if (jexc != 0) {
			return 0
		}
	}
	return l_pixelDelta
	return 0
	return 0
}
var jls_648edae9c5f3 int64 = 0
var jls_a8c4ec363068 int64 = 0

