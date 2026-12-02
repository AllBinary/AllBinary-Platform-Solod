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
// jclass MotionRectangle extends Object implements Cloneable
// jfield MotionRectangle rectangle pixelDeltaVector
var MotionRectangle__sinit int64 = 0
func MotionRectangle__clinit() int64 {
	if (MotionRectangle__sinit != 0) {
		return 0
	}
	MotionRectangle__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MotionRectangle__initFields(this int64) int64 {
	return 0
	return 0
}
func MotionRectangle__init_1(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MotionRectangle__initFields(this)
	jm_setRectangle_1__hO(this, l_rectangle)
	if (jexc != 0) {
		return 0
	}
	jm_setPixelDeltaVector_1__hO(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MotionRectangle__new_1(p_rectangle int64) int64 {
	MotionRectangle__clinit()
	var this int64 = jnew(jcid_MotionRectangle, jsize_MotionRectangle)
	_ = this
	MotionRectangle__init_1(this, p_rectangle)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MotionRectangle__m_getRectangle_0(this int64) int64 {
	return MotionRectangle__uget_rectangle(this)
	return 0
	return 0
}
func MotionRectangle__m_setRectangle_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	MotionRectangle__uset_rectangle(this, l_rectangle)
	return 0
	return 0
}
func MotionRectangle__m_getPixelDeltaVector_0(this int64) int64 {
	return MotionRectangle__uget_pixelDeltaVector(this)
	return 0
	return 0
}
func MotionRectangle__m_setPixelDeltaVector_1__pO(this int64, p_pixelDeltaVector int64) int64 {
	var l_pixelDeltaVector int64 = p_pixelDeltaVector
	_ = l_pixelDeltaVector
	MotionRectangle__uset_pixelDeltaVector(this, l_pixelDeltaVector)
	return 0
	return 0
}
func MotionRectangle__m_clone_0(this int64) int64 {
	var l_motionRectangle int64 = MotionRectangle__new_1(jm_clone_0(jm_getRectangle_0(this)))
	_ = l_motionRectangle
	if (jexc != 0) {
		return 0
	}
	jm_setPixelDeltaVector_1__hO(l_motionRectangle, jm_clone_0(jm_getPixelDeltaVector_0(this)))
	if (jexc != 0) {
		return 0
	}
	return l_motionRectangle
	return 0
	return 0
}

