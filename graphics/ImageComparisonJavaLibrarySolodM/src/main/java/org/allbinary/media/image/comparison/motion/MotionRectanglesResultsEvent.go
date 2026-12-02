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
// jclass MotionRectanglesResultsEvent extends AllBinaryEventObject
// jfield MotionRectanglesResultsEvent frame motionRectangles
var MotionRectanglesResultsEvent__sinit int64 = 0
func MotionRectanglesResultsEvent__clinit() int64 {
	if (MotionRectanglesResultsEvent__sinit != 0) {
		return 0
	}
	MotionRectanglesResultsEvent__sinit = 1
	AllBinaryEventObject__clinit()
	return 0
	return 0
}
func MotionRectanglesResultsEvent__initFields(this int64) int64 {
	return 0
	return 0
}
func MotionRectanglesResultsEvent__init_3(this int64, p_anyType int64, p_frame int64, p_motionRectangles int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	var l_frame int64 = p_frame
	_ = l_frame
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	AllBinaryEventObject__init_1(this, l_anyType)
	if (jexc != 0) {
		return 0
	}
	MotionRectanglesResultsEvent__initFields(this)
	MotionRectanglesResultsEvent__uset_frame(this, l_frame)
	jm_setMotionRectangles_1__hO(this, l_motionRectangles)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MotionRectanglesResultsEvent__new_3(p_anyType int64, p_frame int64, p_motionRectangles int64) int64 {
	MotionRectanglesResultsEvent__clinit()
	var this int64 = jnew(jcid_MotionRectanglesResultsEvent, jsize_MotionRectanglesResultsEvent)
	_ = this
	MotionRectanglesResultsEvent__init_3(this, p_anyType, p_frame, p_motionRectangles)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MotionRectanglesResultsEvent__m_getMotionRectangles_0(this int64) int64 {
	return MotionRectanglesResultsEvent__uget_motionRectangles(this)
	return 0
	return 0
}
func MotionRectanglesResultsEvent__m_setMotionRectangles_1__pO(this int64, p_motionRectangles int64) int64 {
	var l_motionRectangles int64 = p_motionRectangles
	_ = l_motionRectangles
	MotionRectanglesResultsEvent__uset_motionRectangles(this, l_motionRectangles)
	return 0
	return 0
}
func MotionRectanglesResultsEvent__m_getFrame_0(this int64) int64 {
	return MotionRectanglesResultsEvent__uget_frame(this)
	return 0
	return 0
}

