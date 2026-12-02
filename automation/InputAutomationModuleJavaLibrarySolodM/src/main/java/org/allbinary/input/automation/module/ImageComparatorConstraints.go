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
// jpackage org.allbinary.input.automation.module
// jclass ImageComparatorConstraints extends Object implements ImageComparatorConstraintsInterface
// jfield ImageComparatorConstraints logUtil avoidVector maxNonMatchingPixelDeltas doImageComparisonEveryNthFrame
var ImageComparatorConstraints__sinit int64 = 0
func ImageComparatorConstraints__clinit() int64 {
	if (ImageComparatorConstraints__sinit != 0) {
		return 0
	}
	ImageComparatorConstraints__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageComparatorConstraints__initFields(this int64) int64 {
	ImageComparatorConstraints__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparatorConstraints__init_1(this int64, p_doImageComparisonEveryNthFrame int64) int64 {
	var l_doImageComparisonEveryNthFrame int64 = p_doImageComparisonEveryNthFrame
	_ = l_doImageComparisonEveryNthFrame
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageComparatorConstraints__initFields(this)
	ImageComparatorConstraints__uset_doImageComparisonEveryNthFrame(this, l_doImageComparisonEveryNthFrame)
	jm_setAvoidVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparatorConstraints__new_1(p_doImageComparisonEveryNthFrame int64) int64 {
	ImageComparatorConstraints__clinit()
	var this int64 = jnew(jcid_ImageComparatorConstraints, jsize_ImageComparatorConstraints)
	_ = this
	ImageComparatorConstraints__init_1(this, p_doImageComparisonEveryNthFrame)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparatorConstraints__m_getAvoidVector_0(this int64) int64 {
	return ImageComparatorConstraints__uget_avoidVector(this)
	return 0
	return 0
}
func ImageComparatorConstraints__m_isColorAllowed_3__pIOO(this int64, p_frame int64, p_point int64, p_color int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_point int64 = p_point
	_ = l_point
	var l_color int64 = p_color
	_ = l_color
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparatorConstraints__m_isCollisionWithAvoidRectangles_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	var l_isCollsionWithAvoidRectangles int64 = 0
	_ = l_isCollsionWithAvoidRectangles
	var l_avoidVector int64 = jm_getAvoidVector_0(this)
	_ = l_avoidVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_avoidVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69179 bool = true
		_ = jfirst_N69179
		for {
			if (!jfirst_N69179) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69179 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_avoidRectangle int64 = jm_get_1__hI(l_avoidVector, l_index)
			_ = l_avoidRectangle
			if (jexc != 0) {
				break
			}
			if jt(RectangleCollisionUtil__s_isCollision_2__hOO(l_avoidRectangle, l_rectangle)) {
				l_isCollsionWithAvoidRectangles = 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_isCollsionWithAvoidRectangles
	return 0
	return 0
}
func ImageComparatorConstraints__m_isCollisionWithAvoidRectangles_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	var l_isCollsionWithAvoidRectangles int64 = 0
	_ = l_isCollsionWithAvoidRectangles
	var l_avoidVector int64 = jm_getAvoidVector_0(this)
	_ = l_avoidVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_avoidVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69566 bool = true
		_ = jfirst_N69566
		for {
			if (!jfirst_N69566) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69566 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_avoidRectangle int64 = jm_get_1__hI(l_avoidVector, l_index)
			_ = l_avoidRectangle
			if (jexc != 0) {
				break
			}
			if jt(RectangleCollisionUtil__s_isCollision_2__hOO(l_avoidRectangle, l_point)) {
				l_isCollsionWithAvoidRectangles = 1
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_isCollsionWithAvoidRectangles
	return 0
	return 0
}
func ImageComparatorConstraints__m_setAvoidVector_1__pO(this int64, p_avoidVector int64) int64 {
	var l_avoidVector int64 = p_avoidVector
	_ = l_avoidVector
	ImageComparatorConstraints__uset_avoidVector(this, l_avoidVector)
	return 0
	return 0
}
func ImageComparatorConstraints__m_getMaxNonMatchingPixelDeltas_0(this int64) int64 {
	return ImageComparatorConstraints__uget_maxNonMatchingPixelDeltas(this)
	return 0
	return 0
}
func ImageComparatorConstraints__m_setMaxNonMatchingPixelDeltas_1__pI(this int64, p_maxNonMatchingPixelDeltas int64) int64 {
	var l_maxNonMatchingPixelDeltas int64 = p_maxNonMatchingPixelDeltas
	_ = l_maxNonMatchingPixelDeltas
	ImageComparatorConstraints__uset_maxNonMatchingPixelDeltas(this, l_maxNonMatchingPixelDeltas)
	return 0
	return 0
}
func ImageComparatorConstraints__m_isFrameAllowed_1__pI(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_remainder int64 = (jirem((ji((l_frame + 1))), ImageComparatorConstraints__uget_doImageComparisonEveryNthFrame(this)))
	_ = l_remainder
	jm_putF_3__hSOS(ImageComparatorConstraints__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_50e281106535, " Frame: "), jr_strOfLong(l_frame)), jr_literal(&jls_2a45d0ba92a8, " remainder: ")), jr_strOfLong(l_remainder)), jr_literal(&jls_4a7ce70c13a0, " this.doImageComparisonEveryNthFrame: ")), jr_strOfLong(ImageComparatorConstraints__uget_doImageComparisonEveryNthFrame(this))), this, jr_literal(&jls_d85a4e69ff23, "isCollisionWithAvoidRectangles"))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_remainder == 0))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func ImageComparatorConstraints__m_isImageValid_1__pO(this int64, p_bufferedImage int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparatorConstraints__m_log_0(this int64) int64 {
	var l_avoidVector int64 = jm_getAvoidVector_0(this)
	_ = l_avoidVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_avoidVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70439 bool = true
		_ = jfirst_N70439
		for {
			if (!jfirst_N70439) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70439 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_avoidRectangle int64 = jm_get_1__hI(l_avoidVector, l_index)
			_ = l_avoidRectangle
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(ImageComparatorConstraints__uget_logUtil(this), jr_concat(jr_literal(&jls_7d6d35195eb3, "Avoid Rectangle: "), jr_strOf(l_avoidRectangle)), this, jr_literal(&jls_8bc6a02b08ab, "log"))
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
var jls_50e281106535 int64 = 0
var jls_2a45d0ba92a8 int64 = 0
var jls_4a7ce70c13a0 int64 = 0
var jls_d85a4e69ff23 int64 = 0
var jls_7d6d35195eb3 int64 = 0
var jls_8bc6a02b08ab int64 = 0

