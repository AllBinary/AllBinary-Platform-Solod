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
// jpackage org.allbinary.input.media.image
// jclass InputImageIOInterfaceFactory extends Object
var InputImageIOInterfaceFactory__sinit int64 = 0
func InputImageIOInterfaceFactory__clinit() int64 {
	if (InputImageIOInterfaceFactory__sinit != 0) {
		return 0
	}
	InputImageIOInterfaceFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputImageIOInterfaceFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func InputImageIOInterfaceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputImageIOInterfaceFactory__initFields(this)
	return 0
	return 0
}
func InputImageIOInterfaceFactory__new_0() int64 {
	InputImageIOInterfaceFactory__clinit()
	var this int64 = jnew(jcid_InputImageIOInterfaceFactory, jsize_InputImageIOInterfaceFactory)
	_ = this
	InputImageIOInterfaceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputImageIOInterfaceFactory__s_getInstance_1__pO(p_imageType int64) int64 {
	InputImageIOInterfaceFactory__clinit()
	var l_imageType int64 = p_imageType
	_ = l_imageType
	if jt(jb((l_imageType == InputImageType__sget_CAPTURE()))) {
		return CapturedImageInputOutput__new_0()
	} else if jt(jb((l_imageType == InputImageType__sget_COMPARISON()))) {
		return ComparisonImageInputOutput__new_0()
	} else if jt(jb((l_imageType == InputImageType__sget_MOTION()))) {
		return MotionRectanglesImageInputOutput__new_0()
	} else {
		jthrow(Exception__new_1(jr_concat(jr_literal(&jls_2b422a060278, "No ImageIOInterface for: "), jm_toString_0(l_imageType))))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_2b422a060278 int64 = 0

