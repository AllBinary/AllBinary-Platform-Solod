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
// jpackage org.allbinary.input.media.image.capture
// jclass ScreenScavangerRobot extends Object
// jfield ScreenScavangerRobot logUtil commonStrings
var ScreenScavangerRobot__sinit int64 = 0
func ScreenScavangerRobot__clinit() int64 {
	if (ScreenScavangerRobot__sinit != 0) {
		return 0
	}
	ScreenScavangerRobot__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ScreenScavangerRobot__initFields(this int64) int64 {
	ScreenScavangerRobot__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ScreenScavangerRobot__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ScreenScavangerRobot__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ScreenScavangerRobot__initFields(this)
	return 0
	return 0
}
func ScreenScavangerRobot__new_0() int64 {
	ScreenScavangerRobot__clinit()
	var this int64 = jnew(jcid_ScreenScavangerRobot, jsize_ScreenScavangerRobot)
	_ = this
	ScreenScavangerRobot__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ScreenScavangerRobot__m_getScreenAsBufferedImages_0(this int64) int64 {
	jm_putF_3__hSOS(ScreenScavangerRobot__uget_logUtil(this), jgetf_START(ScreenScavangerRobot__uget_commonStrings(this)), this, jr_literal(&jls_e7dee8c47a0d, "getScreenAsBufferedImages"))
	if (jexc != 0) {
		return 0
	}
	var l_dimScreenSize int64 = jm_getScreenSize_0(Toolkit__s_getDefaultToolkit_0())
	_ = l_dimScreenSize
	if (jexc != 0) {
		return 0
	}
	var l_rectScreenSize int64 = Rectangle__new_1(l_dimScreenSize)
	_ = l_rectScreenSize
	if (jexc != 0) {
		return 0
	}
	var l_robotHashtable int64 = jm_get_0(InputRobotFactory__s_getInstance_0())
	_ = l_robotHashtable
	if (jexc != 0) {
		return 0
	}
	var l_bufferedImageArray int64 = jr_newArray(1)
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = 0
	_ = l_index
	var l_inputRobotInterface int64 = jm_get_1__hS(l_robotHashtable, jr_literal(&jls_9904122d42a8, "Java Robot"))
	_ = l_inputRobotInterface
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_bufferedImageArray, l_index, jm_createScreenCapture_1__hO(l_inputRobotInterface, l_rectScreenSize))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ScreenScavangerRobot__uget_logUtil(this), jr_literal(&jls_e117b8dc84ba, "Finish"), this, jr_literal(&jls_e7dee8c47a0d, "getScreenAsBufferedImages"))
	if (jexc != 0) {
		return 0
	}
	return l_bufferedImageArray
	return 0
	return 0
}
var jls_e7dee8c47a0d int64 = 0
var jls_9904122d42a8 int64 = 0
var jls_e117b8dc84ba int64 = 0

