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
// jclass VirtualKeyboardFactory extends Object
var VirtualKeyboardFactory__sinit int64 = 0
var VirtualKeyboardFactory__sv_virtualKeyboard int64 = 0
func VirtualKeyboardFactory__sget_virtualKeyboard() int64 {
	VirtualKeyboardFactory__clinit()
	return VirtualKeyboardFactory__sv_virtualKeyboard
	return 0
}
func VirtualKeyboardFactory__sset_virtualKeyboard(v int64) int64 {
	VirtualKeyboardFactory__clinit()
	VirtualKeyboardFactory__sv_virtualKeyboard = v
	return v
	return 0
}
func VirtualKeyboardFactory__clinit() int64 {
	if (VirtualKeyboardFactory__sinit != 0) {
		return 0
	}
	VirtualKeyboardFactory__sinit = 1
	Object__clinit()
	VirtualKeyboardFactory__sv_virtualKeyboard = VirtualKeyboard__sget_NULL_VIRTUAL_KEYBOARD()
	return 0
	return 0
}
func VirtualKeyboardFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func VirtualKeyboardFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return VirtualKeyboardFactory__initFields(this)
	return 0
}
func VirtualKeyboardFactory__new_0() int64 {
	VirtualKeyboardFactory__clinit()
	var this int64 = jnew(jcid_VirtualKeyboardFactory, jsize_VirtualKeyboardFactory)
	_ = this
	VirtualKeyboardFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func VirtualKeyboardFactory__s_init_1__pO(p_activity int64) int64 {
	VirtualKeyboardFactory__clinit()
	var l_activity int64 = p_activity
	_ = l_activity
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_SDK_VERSION <= 2))) {
		VirtualKeyboardFactory__sset_virtualKeyboard(VirtualKeyboardAPI1__new_1(l_activity))
		if (jexc != 0) {
			return 0
		}
	} else {
		VirtualKeyboardFactory__sset_virtualKeyboard(VirtualKeyboardAPI3__new_1(l_activity))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func VirtualKeyboardFactory__s_getInstance_0() int64 {
	VirtualKeyboardFactory__clinit()
	return VirtualKeyboardFactory__sget_virtualKeyboard()
	return 0
	return 0
}

