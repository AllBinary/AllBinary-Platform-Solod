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
// jclass AllMotionRectangles extends MotionRectangles
var AllMotionRectangles__sinit int64 = 0
var AllMotionRectangles__sv_NAME int64 = 0
func AllMotionRectangles__sget_NAME() int64 {
	AllMotionRectangles__clinit()
	return AllMotionRectangles__sv_NAME
	return 0
}
func AllMotionRectangles__sset_NAME(v int64) int64 {
	AllMotionRectangles__clinit()
	AllMotionRectangles__sv_NAME = v
	return v
	return 0
}
func AllMotionRectangles__clinit() int64 {
	if (AllMotionRectangles__sinit != 0) {
		return 0
	}
	AllMotionRectangles__sinit = 1
	MotionRectangles__clinit()
	AllMotionRectangles__sv_NAME = jr_literal(&jls_2b7ad6db39d3, "allMotionRectangles_")
	return 0
	return 0
}
func AllMotionRectangles__initFields(this int64) int64 {
	return 0
	return 0
}
func AllMotionRectangles__init_1(this int64, p_imageComparisonResult int64) int64 {
	var l_imageComparisonResult int64 = p_imageComparisonResult
	_ = l_imageComparisonResult
	MotionRectangles__init_2(this, AllMotionRectangles__uget_NAME(this), l_imageComparisonResult)
	if (jexc != 0) {
		return 0
	}
	AllMotionRectangles__initFields(this)
	jm_createMotionRectangles_1__hO(this, l_imageComparisonResult)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllMotionRectangles__new_1(p_imageComparisonResult int64) int64 {
	AllMotionRectangles__clinit()
	var this int64 = jnew(jcid_AllMotionRectangles, jsize_AllMotionRectangles)
	_ = this
	AllMotionRectangles__init_1(this, p_imageComparisonResult)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllMotionRectangles__m_createMotionRectangles_1__pO(this int64, p_imageComparisonInfo int64) int64 {
	var l_imageComparisonInfo int64 = p_imageComparisonInfo
	_ = l_imageComparisonInfo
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
		var jfirst_N67928 bool = true
		_ = jfirst_N67928
		for {
			if (!jfirst_N67928) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67928 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_pixelDelta int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_pixelDelta
			if (jexc != 0) {
				break
			}
			jm_addPixelDeltaToAMotionRectangle_1__hO(this, l_pixelDelta)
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
func AllMotionRectangles__m_addPixelDeltaToExistingMotionRectangle_1__pO(this int64, p_pixelDelta int64) int64 {
	var l_pixelDelta int64 = p_pixelDelta
	_ = l_pixelDelta
	var l_vector int64 = jm_getVector_0(this)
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
		var jfirst_N68245 bool = true
		_ = jfirst_N68245
		for {
			if (!jfirst_N68245) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68245 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_motionRectangle int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_motionRectangle
			if (jexc != 0) {
				break
			}
			if jt(AllMotionRectangles__u_shouldPixelDeltaPartOfMotionRectangle_2__hOO(this, l_motionRectangle, l_pixelDelta)) {
				var l_newWidth int64 = ji((jm_getX_0(jm_getPoint_0(l_pixelDelta)) - jgetf_x(jm_getRectangle_0(l_motionRectangle))))
				_ = l_newWidth
				if (jexc != 0) {
					break
				}
				var l_newHeight int64 = ji((jm_getY_0(jm_getPoint_0(l_pixelDelta)) - jgetf_y(jm_getRectangle_0(l_motionRectangle))))
				_ = l_newHeight
				if (jexc != 0) {
					break
				}
				if jt(jb((l_newWidth < jgetf_width(jm_getRectangle_0(l_motionRectangle))))) {
					l_newWidth = jgetf_width(jm_getRectangle_0(l_motionRectangle))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((l_newHeight < jgetf_height(jm_getRectangle_0(l_motionRectangle))))) {
					l_newHeight = jgetf_height(jm_getRectangle_0(l_motionRectangle))
					if (jexc != 0) {
						break
					}
				}
				jm_setSize_2__hII(jm_getRectangle_0(l_motionRectangle), l_newWidth, l_newHeight)
				if (jexc != 0) {
					break
				}
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func AllMotionRectangles__m_addPixelDeltaToAMotionRectangle_1__pO(this int64, p_pixelDelta int64) int64 {
	var l_pixelDelta int64 = p_pixelDelta
	_ = l_pixelDelta
	if jt(jnot(AllMotionRectangles__u_addPixelDeltaToExistingMotionRectangle_1__hO(this, l_pixelDelta))) {
		var l_newRectangle int64 = Rectangle__new_4(jm_getX_0(jm_getPoint_0(l_pixelDelta)), jm_getY_0(jm_getPoint_0(l_pixelDelta)), 1, 1)
		_ = l_newRectangle
		if (jexc != 0) {
			return 0
		}
		var l_motionRectangle int64 = MotionRectangle__new_1(l_newRectangle)
		_ = l_motionRectangle
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(jm_getPixelDeltaVector_0(l_motionRectangle), l_pixelDelta)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(jm_getVector_0(this), l_motionRectangle)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AllMotionRectangles__m_shouldPixelDeltaPartOfMotionRectangle_2__pOO(this int64, p_motionRectangle int64, p_pixelDelta int64) int64 {
	var l_motionRectangle int64 = p_motionRectangle
	_ = l_motionRectangle
	var l_pixelDelta int64 = p_pixelDelta
	_ = l_pixelDelta
	var l_isPixelLeftOfTheRectangle int64 = 0
	_ = l_isPixelLeftOfTheRectangle
	if jt(jb((jgetf_y(jm_getRectangle_0(l_motionRectangle)) > jm_getY_0(jm_getPoint_0(l_pixelDelta))))) {
		jthrow(Exception__new_1(jr_literal(&jls_531568ef2bf7, "PixelAboveTheRectangle")))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jgetf_x(jm_getRectangle_0(l_motionRectangle)) > jm_getX_0(jm_getPoint_0(l_pixelDelta))))) {
		l_isPixelLeftOfTheRectangle = 1
	}
	if jt(jnot(l_isPixelLeftOfTheRectangle)) {
		return jm_isPixelDeltaLikelyPartOfMotionRectangle_2__hOO(this, l_motionRectangle, l_pixelDelta)
	}
	return 0
	return 0
	return 0
}
func AllMotionRectangles__m_isPixelDeltaLikelyPartOfMotionRectangle_2__pOO(this int64, p_motionRectangle int64, p_pixelDelta int64) int64 {
	var l_motionRectangle int64 = p_motionRectangle
	_ = l_motionRectangle
	var l_pixelDelta int64 = p_pixelDelta
	_ = l_pixelDelta
	var l_maxX int64 = ji((jgetf_x(jm_getRectangle_0(l_motionRectangle)) + jgetf_width(jm_getRectangle_0(l_motionRectangle))))
	_ = l_maxX
	if (jexc != 0) {
		return 0
	}
	var l_maxY int64 = ji((jgetf_y(jm_getRectangle_0(l_motionRectangle)) + jgetf_height(jm_getRectangle_0(l_motionRectangle))))
	_ = l_maxY
	if (jexc != 0) {
		return 0
	}
	var l_horizontalDistance int64 = ji((jm_getX_0(jm_getPoint_0(l_pixelDelta)) - l_maxX))
	_ = l_horizontalDistance
	if (jexc != 0) {
		return 0
	}
	var l_verticalDistance int64 = ji((jm_getY_0(jm_getPoint_0(l_pixelDelta)) - l_maxY))
	_ = l_verticalDistance
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_horizontalDistance < AllMotionRectangles__uget_MAX_PIXEL_DISTANCE_THRESHOLD(this)))) && jt(jb((l_verticalDistance < AllMotionRectangles__uget_MAX_PIXEL_DISTANCE_THRESHOLD(this))))))) {
		return 1
	}
	return 0
	return 0
	return 0
}
var jls_2b7ad6db39d3 int64 = 0
var jls_531568ef2bf7 int64 = 0

