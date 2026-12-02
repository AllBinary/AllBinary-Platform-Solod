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
// jpackage org.allbinary.media.image.comparison
// jclass ChangedPixelsUtil extends Object
var ChangedPixelsUtil__sinit int64 = 0
var ChangedPixelsUtil__sv_START_X int64 = 0
func ChangedPixelsUtil__sget_START_X() int64 {
	ChangedPixelsUtil__clinit()
	return ChangedPixelsUtil__sv_START_X
	return 0
}
func ChangedPixelsUtil__sset_START_X(v int64) int64 {
	ChangedPixelsUtil__clinit()
	ChangedPixelsUtil__sv_START_X = v
	return v
	return 0
}
var ChangedPixelsUtil__sv_START_Y int64 = 0
func ChangedPixelsUtil__sget_START_Y() int64 {
	ChangedPixelsUtil__clinit()
	return ChangedPixelsUtil__sv_START_Y
	return 0
}
func ChangedPixelsUtil__sset_START_Y(v int64) int64 {
	ChangedPixelsUtil__clinit()
	ChangedPixelsUtil__sv_START_Y = v
	return v
	return 0
}
var ChangedPixelsUtil__sv_OFFSET int64 = 0
func ChangedPixelsUtil__sget_OFFSET() int64 {
	ChangedPixelsUtil__clinit()
	return ChangedPixelsUtil__sv_OFFSET
	return 0
}
func ChangedPixelsUtil__sset_OFFSET(v int64) int64 {
	ChangedPixelsUtil__clinit()
	ChangedPixelsUtil__sv_OFFSET = v
	return v
	return 0
}
var ChangedPixelsUtil__sv_SCAN_SIZE int64 = 0
func ChangedPixelsUtil__sget_SCAN_SIZE() int64 {
	ChangedPixelsUtil__clinit()
	return ChangedPixelsUtil__sv_SCAN_SIZE
	return 0
}
func ChangedPixelsUtil__sset_SCAN_SIZE(v int64) int64 {
	ChangedPixelsUtil__clinit()
	ChangedPixelsUtil__sv_SCAN_SIZE = v
	return v
	return 0
}
var ChangedPixelsUtil__sv_CLEAR_INT_ARRAY int64 = 0
func ChangedPixelsUtil__sget_CLEAR_INT_ARRAY() int64 {
	ChangedPixelsUtil__clinit()
	return ChangedPixelsUtil__sv_CLEAR_INT_ARRAY
	return 0
}
func ChangedPixelsUtil__sset_CLEAR_INT_ARRAY(v int64) int64 {
	ChangedPixelsUtil__clinit()
	ChangedPixelsUtil__sv_CLEAR_INT_ARRAY = v
	return v
	return 0
}
func ChangedPixelsUtil__clinit() int64 {
	if (ChangedPixelsUtil__sinit != 0) {
		return 0
	}
	ChangedPixelsUtil__sinit = 1
	Object__clinit()
	ChangedPixelsUtil__sv_START_X = 0
	ChangedPixelsUtil__sv_START_Y = 0
	ChangedPixelsUtil__sv_OFFSET = 0
	ChangedPixelsUtil__sv_SCAN_SIZE = 0
	ChangedPixelsUtil__sv_CLEAR_INT_ARRAY = jr_newArray(ji((jr_ival(1800) * 1600)))
	return 0
	return 0
}
func ChangedPixelsUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ChangedPixelsUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ChangedPixelsUtil__initFields(this)
	return 0
	return 0
}
func ChangedPixelsUtil__new_0() int64 {
	ChangedPixelsUtil__clinit()
	var this int64 = jnew(jcid_ChangedPixelsUtil, jsize_ChangedPixelsUtil)
	_ = this
	ChangedPixelsUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ChangedPixelsUtil__s_generateBufferedImageChacheables_1__pO(p_imageComparisonInfo int64) int64 {
	ChangedPixelsUtil__clinit()
	var l_imageComparisonInfo int64 = p_imageComparisonInfo
	_ = l_imageComparisonInfo
	var l_bufferedImageCacheables int64 = 0
	_ = l_bufferedImageCacheables
	var l_originalBufferedImage int64 = jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 0)
	_ = l_originalBufferedImage
	if (jexc != 0) {
		return 0
	}
	l_bufferedImageCacheables = jr_newArray(2)
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageInfo int64 = BufferedImageInfoFactory__s_getInstance_3__hIII(jgetf_imageWidth(l_imageComparisonInfo), jgetf_imageHeight(l_imageComparisonInfo), jm_getType_0(l_originalBufferedImage))
	_ = l_bufferedImageInfo
	if (jexc != 0) {
		return 0
	}
	var l_poolInterface int64 = BufferedImagePoolSingleton__s_getInstance_0()
	_ = l_poolInterface
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68472 bool = true
		_ = jfirst_N68472
		for {
			if (!jfirst_N68472) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68472 = false
			if (!jt(jb((l_index < jr_alen(l_bufferedImageCacheables))))) {
				break
			}
			var l_bufferedImageCacheable int64 = jm_remove_1__hO(l_poolInterface, l_bufferedImageInfo)
			_ = l_bufferedImageCacheable
			if (jexc != 0) {
				break
			}
			jr_aset(l_bufferedImageCacheables, l_index, l_bufferedImageCacheable)
			if (jexc != 0) {
				break
			}
			jm_setRGB_7__hIIIIAII(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, l_index)), ChangedPixelsUtil__sget_START_X(), ChangedPixelsUtil__sget_START_Y(), jm_getWidth_0(l_bufferedImageInfo), jm_getHeight_0(l_bufferedImageInfo), ChangedPixelsUtil__sget_CLEAR_INT_ARRAY(), ChangedPixelsUtil__sget_OFFSET(), ChangedPixelsUtil__sget_SCAN_SIZE())
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getNonMatchingPixelVector_0(l_imageComparisonInfo)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68912 bool = true
		_ = jfirst_N68912
		for {
			if (!jfirst_N68912) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68912 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_pixelDelta int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_pixelDelta
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getColorDelta_0(l_pixelDelta) == 0))) {
				jr_print(jr_literal(&jls_5dfe5cf66be0, "ColorDelta"))
				if (jexc != 0) {
					break
				}
				System__s_exit_1__hI(0)
				if (jexc != 0) {
					break
				}
			}
			jm_setRGB_3__hIII(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 0)), jm_getX_0(jm_getPoint_0(l_pixelDelta)), jm_getY_0(jm_getPoint_0(l_pixelDelta)), jm_getRgb1_0(jm_getColorDelta_0(l_pixelDelta)))
			if (jexc != 0) {
				break
			}
			jm_setRGB_3__hIII(jm_getBufferedImage_0(jr_aget(l_bufferedImageCacheables, 1)), jm_getX_0(jm_getPoint_0(l_pixelDelta)), jm_getY_0(jm_getPoint_0(l_pixelDelta)), jm_getRgb2_0(jm_getColorDelta_0(l_pixelDelta)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImageCacheables
	return 0
	return 0
}
var jls_5dfe5cf66be0 int64 = 0

