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
// jclass ImageComparator extends Object
// jfield ImageComparator imageComparatorConstraintsInterface
var ImageComparator__sinit int64 = 0
func ImageComparator__clinit() int64 {
	if (ImageComparator__sinit != 0) {
		return 0
	}
	ImageComparator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageComparator__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageComparator__init_1(this int64, p_imageComparatorConstraintsInterface int64) int64 {
	var l_imageComparatorConstraintsInterface int64 = p_imageComparatorConstraintsInterface
	_ = l_imageComparatorConstraintsInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageComparator__initFields(this)
	ImageComparator__uset_imageComparatorConstraintsInterface(this, l_imageComparatorConstraintsInterface)
	return 0
	return 0
}
func ImageComparator__new_1(p_imageComparatorConstraintsInterface int64) int64 {
	ImageComparator__clinit()
	var this int64 = jnew(jcid_ImageComparator, jsize_ImageComparator)
	_ = this
	ImageComparator__init_1(this, p_imageComparatorConstraintsInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparator__m_process_2__pOO(this int64, p_imageComparisonInfo int64, p_point int64) int64 {
	var l_imageComparisonInfo int64 = p_imageComparisonInfo
	_ = l_imageComparisonInfo
	var l_point int64 = p_point
	_ = l_point
	var l_isCollsionWithAvoidRectangles int64 = jm_isCollisionWithAvoidRectangles_1__hO(ImageComparator__uget_imageComparatorConstraintsInterface(this), l_point)
	_ = l_isCollsionWithAvoidRectangles
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(l_isCollsionWithAvoidRectangles)) {
		var l_rgb1 int64 = jm_getRGB_2__hII(jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 0), jm_getX_0(l_point), jm_getY_0(l_point))
		_ = l_rgb1
		if (jexc != 0) {
			return 0
		}
		var l_rgb2 int64 = jm_getRGB_2__hII(jr_aget(jm_getBufferedImages_0(l_imageComparisonInfo), 1), jm_getX_0(l_point), jm_getY_0(l_point))
		_ = l_rgb2
		if (jexc != 0) {
			return 0
		}
		var l_automaticCacheInterface int64 = ColorCacheFactory__s_getInstance_0()
		_ = l_automaticCacheInterface
		if (jexc != 0) {
			return 0
		}
		var l_colorInteger int64 = Integer__s_valueOf_1__hI(l_rgb1)
		_ = l_colorInteger
		if (jexc != 0) {
			return 0
		}
		var l_colorCacheable int64 = jm_get_1__hO(l_automaticCacheInterface, l_colorInteger)
		_ = l_colorCacheable
		if (jexc != 0) {
			return 0
		}
		var l_color int64 = jm_getColor_0(l_colorCacheable)
		_ = l_color
		if (jexc != 0) {
			return 0
		}
		var l_colorInteger2 int64 = Integer__s_valueOf_1__hI(l_rgb2)
		_ = l_colorInteger2
		if (jexc != 0) {
			return 0
		}
		var l_colorCacheable2 int64 = jm_get_1__hO(l_automaticCacheInterface, l_colorInteger)
		_ = l_colorCacheable2
		if (jexc != 0) {
			return 0
		}
		var l_color2 int64 = jm_getColor_0(l_colorCacheable)
		_ = l_color2
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jm_isColorAllowed_3__hIOO(ImageComparator__uget_imageComparatorConstraintsInterface(this), 0, l_point, l_color)) || jt(jm_isColorAllowed_3__hIOO(ImageComparator__uget_imageComparatorConstraintsInterface(this), 1, l_point, l_color2))))) {
			if jt(jb((jr_iabs(ji((l_rgb1 - l_rgb2))) <= jm_getTolerance_0(l_imageComparisonInfo)))) {
				jsetf_pixelsThatMatch(l_imageComparisonInfo, ji((jgetf_pixelsThatMatch(l_imageComparisonInfo) + 1)))
			} else {
				jm_add_1__hU(l_imageComparisonInfo, PixelDeltaFactory__s_getInstance_4__hIIII(jm_getX_0(l_point), jm_getY_0(l_point), l_rgb1, l_rgb2))
				if (jexc != 0) {
					return 0
				}
			}
		}
	} else {
		jsetf_pixelsIgnored(l_imageComparisonInfo, ji((jgetf_pixelsIgnored(l_imageComparisonInfo) + 1)))
	}
	return 0
	return 0
}
func ImageComparator__m_compare_5__pOOOOI(this int64, p_bufferedImage1 int64, p_bufferedImage2 int64, p_frameOne int64, p_frameTwo int64, p_tolerance int64) int64 {
	var l_bufferedImage1 int64 = p_bufferedImage1
	_ = l_bufferedImage1
	var l_bufferedImage2 int64 = p_bufferedImage2
	_ = l_bufferedImage2
	var l_frameOne int64 = p_frameOne
	_ = l_frameOne
	var l_frameTwo int64 = p_frameTwo
	_ = l_frameTwo
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	return jm_compare_6__hOOOOIS(this, l_bufferedImage1, l_bufferedImage2, l_frameOne, l_frameTwo, l_tolerance, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	return 0
	return 0
}
func ImageComparator__m_compare_6__pOOOOIS(this int64, p_bufferedImage1 int64, p_bufferedImage2 int64, p_frameOne int64, p_frameTwo int64, p_tolerance int64, p_name int64) int64 {
	var l_bufferedImage1 int64 = p_bufferedImage1
	_ = l_bufferedImage1
	var l_bufferedImage2 int64 = p_bufferedImage2
	_ = l_bufferedImage2
	var l_frameOne int64 = p_frameOne
	_ = l_frameOne
	var l_frameTwo int64 = p_frameTwo
	_ = l_frameTwo
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	var l_name int64 = p_name
	_ = l_name
	if jt(jb((jt(jb((l_bufferedImage1 == 0))) || jt(jb((l_bufferedImage2 == 0)))))) {
		jthrow(Exception__new_1(jr_literal(&jls_44d4930d6e18, "Input images must not be null.")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_imageComparisonInfo int64 = ImageComparisonResult__new_6(l_name, l_bufferedImage1, l_bufferedImage2, l_frameOne, l_frameTwo, l_tolerance)
	_ = l_imageComparisonInfo
	if (jexc != 0) {
		return 0
	}
	{
		var l_indexY int64 = 0
		_ = l_indexY
		var jfirst_N70214 bool = true
		_ = jfirst_N70214
		for {
			if (!jfirst_N70214) {
				l_indexY = ji((l_indexY + 1))
			}
			jfirst_N70214 = false
			if (!jt(jb((l_indexY < jgetf_imageHeight(l_imageComparisonInfo))))) {
				break
			}
			{
				var l_indexX int64 = 0
				_ = l_indexX
				var jfirst_N70222 bool = true
				_ = jfirst_N70222
				for {
					if (!jfirst_N70222) {
						l_indexX = ji((l_indexX + 1))
					}
					jfirst_N70222 = false
					if (!jt(jb((l_indexX < jgetf_imageWidth(l_imageComparisonInfo))))) {
						break
					}
					jm_process_2__hOU(this, l_imageComparisonInfo, jm_createXY_2__hII(PointFactory__s_getInstance_0(), l_indexX, l_indexY))
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_size_0(jm_getNonMatchingPixelVector_0(l_imageComparisonInfo)) > jm_getMaxNonMatchingPixelDeltas_0(ImageComparator__uget_imageComparatorConstraintsInterface(this))))) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_imageComparisonInfo
	return 0
	return 0
}
var jls_44d4930d6e18 int64 = 0

