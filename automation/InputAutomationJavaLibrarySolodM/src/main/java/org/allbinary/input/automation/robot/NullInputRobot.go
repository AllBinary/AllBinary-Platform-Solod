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
// jpackage org.allbinary.input.automation.robot
// jclass NullInputRobot extends AbstractInputRobot implements InputRobotInterface
// jfield NullInputRobot logUtil
var NullInputRobot__sinit int64 = 0
var NullInputRobot__sv_LIBRARY_NAME int64 = 0
func NullInputRobot__sget_LIBRARY_NAME() int64 {
	NullInputRobot__clinit()
	return NullInputRobot__sv_LIBRARY_NAME
	return 0
}
func NullInputRobot__sset_LIBRARY_NAME(v int64) int64 {
	NullInputRobot__clinit()
	NullInputRobot__sv_LIBRARY_NAME = v
	return v
	return 0
}
var NullInputRobot__sv_NAME int64 = 0
func NullInputRobot__sget_NAME() int64 {
	NullInputRobot__clinit()
	return NullInputRobot__sv_NAME
	return 0
}
func NullInputRobot__sset_NAME(v int64) int64 {
	NullInputRobot__clinit()
	NullInputRobot__sv_NAME = v
	return v
	return 0
}
func NullInputRobot__clinit() int64 {
	if (NullInputRobot__sinit != 0) {
		return 0
	}
	NullInputRobot__sinit = 1
	AbstractInputRobot__clinit()
	NullInputRobot__sv_LIBRARY_NAME = jr_literal(&jls_9b41ef67651c, "null")
	NullInputRobot__sv_NAME = jr_literal(&jls_0e4575b334d3, "NULL")
	return 0
	return 0
}
func NullInputRobot__initFields(this int64) int64 {
	NullInputRobot__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__init_0(this int64) int64 {
	AbstractInputRobot__init_1(this, 0)
	if (jexc != 0) {
		return 0
	}
	NullInputRobot__initFields(this)
	return 0
	return 0
}
func NullInputRobot__new_0() int64 {
	NullInputRobot__clinit()
	var this int64 = jnew(jcid_NullInputRobot, jsize_NullInputRobot)
	_ = this
	NullInputRobot__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NullInputRobot__m_getName_0(this int64) int64 {
	return NullInputRobot__sget_NAME()
	return 0
	return 0
}
func NullInputRobot__m_getHelpSet_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NullInputRobot__m_getMousePoint_0(this int64) int64 {
	return PointFactory__s_getInstance_2__hII(0, 0)
	return 0
	return 0
}
func NullInputRobot__m_keyPress_1__pO(this int64, p_keycode int64) int64 {
	var l_keycode int64 = p_keycode
	_ = l_keycode
	jm_putF_3__hSOS(NullInputRobot__uget_logUtil(this), jr_concat(jr_literal(&jls_6b4a1bb83626, "KeyCode: "), jr_strOf(l_keycode)), this, jr_literal(&jls_2565f625ef0c, "keyPress"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_keyRelease_1__pO(this int64, p_keycode int64) int64 {
	var l_keycode int64 = p_keycode
	_ = l_keycode
	jm_putF_3__hSOS(NullInputRobot__uget_logUtil(this), jr_concat(jr_literal(&jls_6b4a1bb83626, "KeyCode: "), jr_strOf(l_keycode)), this, jr_literal(&jls_42dc9cb62568, "keyRelease"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_mouseMove_2__pOO(this int64, p_x int64, p_y int64) int64 {
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	jm_putF_3__hSOS(NullInputRobot__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_41c85481c6ea, "X: "), jr_strOf(l_x)), jr_literal(&jls_ddc0f156f5f4, " Y: ")), jr_strOf(l_y)), this, jr_literal(&jls_70f8b2972ff8, "mouseMove"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_mousePress_1__pO(this int64, p_buttons int64) int64 {
	var l_buttons int64 = p_buttons
	_ = l_buttons
	jm_putF_3__hSOS(NullInputRobot__uget_logUtil(this), jr_concat(jr_literal(&jls_b43f94bc00ee, "Buttons: "), jr_strOf(l_buttons)), this, jr_literal(&jls_7c14306b52ec, "mousePress"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_mouseRelease_1__pO(this int64, p_buttons int64) int64 {
	var l_buttons int64 = p_buttons
	_ = l_buttons
	jm_putF_3__hSOS(NullInputRobot__uget_logUtil(this), jr_concat(jr_literal(&jls_b43f94bc00ee, "Buttons: "), jr_strOf(l_buttons)), this, jr_literal(&jls_867bb06e970e, "mouseRelease"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_createScreenCapture_1__pO(this int64, p_screenRect int64) int64 {
	var l_screenRect int64 = p_screenRect
	_ = l_screenRect
	return 0
	return 0
	return 0
}
func NullInputRobot__m_delay_1__pO(this int64, p_ms int64) int64 {
	var l_ms int64 = p_ms
	_ = l_ms
	return 0
	return 0
}
func NullInputRobot__m_getAutoDelay_0(this int64) int64 {
	return ((-1))
	return 0
	return 0
}
func NullInputRobot__m_getPixelColor_2__pOO(this int64, p_x int64, p_y int64) int64 {
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	return 0
	return 0
	return 0
}
func NullInputRobot__m_isAutoWaitForIdle_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NullInputRobot__m_mouseWheel_1__pO(this int64, p_wheelAmt int64) int64 {
	var l_wheelAmt int64 = p_wheelAmt
	_ = l_wheelAmt
	return 0
	return 0
}
func NullInputRobot__m_setAutoDelay_1__pO(this int64, p_ms int64) int64 {
	var l_ms int64 = p_ms
	_ = l_ms
	return 0
	return 0
}
func NullInputRobot__m_setAutoWaitForIdle_1__pZ(this int64, p_isOn int64) int64 {
	var l_isOn int64 = p_isOn
	_ = l_isOn
	return 0
	return 0
}
func NullInputRobot__m_toString_0(this int64) int64 {
	return jr_literal(&jls_6effcc4a15e8, "DirectXWindowsInputRobot")
	return 0
	return 0
}
func NullInputRobot__m_waitForIdle_0(this int64) int64 {
	return 0
	return 0
}
func NullInputRobot__m_mouseMove_1__pO(this int64, p_point int64) int64 {
	var l_point int64 = p_point
	_ = l_point
	AbstractInputRobot__m_mouseMove_1__hO(this, l_point)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_mouseMoveToTarget_1__pO(this int64, p_rectangle int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	AbstractInputRobot__m_mouseMoveToTarget_1__hO(this, l_rectangle)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NullInputRobot__m_mouseMoveToTarget_3__pOOO(this int64, p_rectangle int64, p_x int64, p_y int64) int64 {
	var l_rectangle int64 = p_rectangle
	_ = l_rectangle
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	AbstractInputRobot__m_mouseMoveToTarget_3__hOOO(this, l_rectangle, l_x, l_y)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_9b41ef67651c int64 = 0
var jls_0e4575b334d3 int64 = 0
var jls_6b4a1bb83626 int64 = 0
var jls_2565f625ef0c int64 = 0
var jls_42dc9cb62568 int64 = 0
var jls_41c85481c6ea int64 = 0
var jls_ddc0f156f5f4 int64 = 0
var jls_70f8b2972ff8 int64 = 0
var jls_b43f94bc00ee int64 = 0
var jls_7c14306b52ec int64 = 0
var jls_867bb06e970e int64 = 0
var jls_6effcc4a15e8 int64 = 0

