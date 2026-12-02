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
// jclass MotionRectangleConstraints extends Object implements MotionRectangleConstraintsInterface
// jfield MotionRectangleConstraints minDimension maxDimension maxMotionRectangles minArea
var MotionRectangleConstraints__sinit int64 = 0
func MotionRectangleConstraints__clinit() int64 {
	if (MotionRectangleConstraints__sinit != 0) {
		return 0
	}
	MotionRectangleConstraints__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MotionRectangleConstraints__initFields(this int64) int64 {
	return 0
	return 0
}
func MotionRectangleConstraints__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MotionRectangleConstraints__initFields(this)
	return 0
	return 0
}
func MotionRectangleConstraints__new_0() int64 {
	MotionRectangleConstraints__clinit()
	var this int64 = jnew(jcid_MotionRectangleConstraints, jsize_MotionRectangleConstraints)
	_ = this
	MotionRectangleConstraints__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MotionRectangleConstraints__m_getMinDimension_0(this int64) int64 {
	return MotionRectangleConstraints__uget_minDimension(this)
	return 0
	return 0
}
func MotionRectangleConstraints__m_getMaxDimension_0(this int64) int64 {
	return MotionRectangleConstraints__uget_maxDimension(this)
	return 0
	return 0
}
func MotionRectangleConstraints__m_isTooSmall_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	if jt(jb((jt(jb((jgetf_width(l_rectangle) < jgetf_width(jm_getMinDimension_0(this))))) || jt(jb((jgetf_height(l_rectangle) < jgetf_height(jm_getMinDimension_0(this)))))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func MotionRectangleConstraints__m_isAreaTooSmall_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	if jt(jb((ji((jgetf_width(l_rectangle) * jgetf_height(l_rectangle))) < jm_getMinArea_0(this)))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func MotionRectangleConstraints__m_isTooBig_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	if jt(jb((jt(jb((jgetf_width(l_rectangle) > jgetf_width(jm_getMaxDimension_0(this))))) || jt(jb((jgetf_height(l_rectangle) > jgetf_height(jm_getMaxDimension_0(this)))))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func MotionRectangleConstraints__m_isValid_3__pOOO(this int64, p_frame int64, p_bufferedImage int64, p_rectangle int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MotionRectangleConstraints__m_setMinDimension_1__pO(this int64, p_minDimension int64) int64 {
	var l_minDimension int64 = p_minDimension
	_ = l_minDimension
	MotionRectangleConstraints__uset_minDimension(this, l_minDimension)
	return 0
	return 0
}
func MotionRectangleConstraints__m_setMaxDimension_1__pO(this int64, p_maxDimension int64) int64 {
	var l_maxDimension int64 = p_maxDimension
	_ = l_maxDimension
	MotionRectangleConstraints__uset_maxDimension(this, l_maxDimension)
	return 0
	return 0
}
func MotionRectangleConstraints__m_getMaxMotionRectangles_0(this int64) int64 {
	return MotionRectangleConstraints__uget_maxMotionRectangles(this)
	return 0
	return 0
}
func MotionRectangleConstraints__m_setMaxMotionRectangles_1__pI(this int64, p_maxMotionRectangles int64) int64 {
	var l_maxMotionRectangles int64 = p_maxMotionRectangles
	_ = l_maxMotionRectangles
	MotionRectangleConstraints__uset_maxMotionRectangles(this, l_maxMotionRectangles)
	return 0
	return 0
}
func MotionRectangleConstraints__m_getMinArea_0(this int64) int64 {
	return MotionRectangleConstraints__uget_minArea(this)
	return 0
	return 0
}
func MotionRectangleConstraints__m_setMinArea_1__pI(this int64, p_minArea int64) int64 {
	var l_minArea int64 = p_minArea
	_ = l_minArea
	MotionRectangleConstraints__uset_minArea(this, l_minArea)
	return 0
	return 0
}

