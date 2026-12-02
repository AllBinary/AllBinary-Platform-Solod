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
// jpackage org.allbinary.android.input
// jclass VirtualKeyboard extends Object
var VirtualKeyboard__sinit int64 = 0
var VirtualKeyboard__sv_NULL_VIRTUAL_KEYBOARD int64 = 0
func VirtualKeyboard__sget_NULL_VIRTUAL_KEYBOARD() int64 {
	VirtualKeyboard__clinit()
	return VirtualKeyboard__sv_NULL_VIRTUAL_KEYBOARD
	return 0
}
func VirtualKeyboard__sset_NULL_VIRTUAL_KEYBOARD(v int64) int64 {
	VirtualKeyboard__clinit()
	VirtualKeyboard__sv_NULL_VIRTUAL_KEYBOARD = v
	return v
	return 0
}
func VirtualKeyboard__clinit() int64 {
	if (VirtualKeyboard__sinit != 0) {
		return 0
	}
	VirtualKeyboard__sinit = 1
	Object__clinit()
	VirtualKeyboard__sv_NULL_VIRTUAL_KEYBOARD = VirtualKeyboard__new_0()
	return 0
	return 0
}
func VirtualKeyboard__initFields(this int64) int64 {
	return 0
	return 0
}
func VirtualKeyboard__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return VirtualKeyboard__initFields(this)
	return 0
}
func VirtualKeyboard__new_0() int64 {
	VirtualKeyboard__clinit()
	var this int64 = jnew(jcid_VirtualKeyboard, jsize_VirtualKeyboard)
	_ = this
	VirtualKeyboard__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func VirtualKeyboard__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
	var l_eventObject int64 = p_eventObject
	_ = l_eventObject
	ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func VirtualKeyboard__m_onVirtualKeyboardEvent_1__pO(this int64, p_virtualKeyboardEvent int64) int64 {
	var l_virtualKeyboardEvent int64 = p_virtualKeyboardEvent
	_ = l_virtualKeyboardEvent
	return 0
	return 0
}
func VirtualKeyboard__m_forceHide_0(this int64) int64 {
	return 0
	return 0
}
func VirtualKeyboard__m_hide_0(this int64) int64 {
	return 0
	return 0
}

