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
// jpackage org.allbinary.android.api16
// jclass ActivityFractureUtilAPI16 extends ActivityFractureUtilAPI5
var ActivityFractureUtilAPI16__sinit int64 = 0
var ActivityFractureUtilAPI16__sv_instance16 int64 = 0
func ActivityFractureUtilAPI16__sget_instance16() int64 {
	ActivityFractureUtilAPI16__clinit()
	return ActivityFractureUtilAPI16__sv_instance16
	return 0
}
func ActivityFractureUtilAPI16__sset_instance16(v int64) int64 {
	ActivityFractureUtilAPI16__clinit()
	ActivityFractureUtilAPI16__sv_instance16 = v
	return v
	return 0
}
func ActivityFractureUtilAPI16__clinit() int64 {
	if (ActivityFractureUtilAPI16__sinit != 0) {
		return 0
	}
	ActivityFractureUtilAPI16__sinit = 1
	ActivityFractureUtilAPI5__clinit()
	ActivityFractureUtilAPI16__sv_instance16 = ActivityFractureUtilAPI16__new_0()
	return 0
	return 0
}
func ActivityFractureUtilAPI16__initFields(this int64) int64 {
	return 0
	return 0
}
func ActivityFractureUtilAPI16__init_0(this int64) int64 {
	ActivityFractureUtilAPI5__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ActivityFractureUtilAPI16__initFields(this)
	return 0
}
func ActivityFractureUtilAPI16__new_0() int64 {
	ActivityFractureUtilAPI16__clinit()
	var this int64 = jnew(jcid_ActivityFractureUtilAPI16, jsize_ActivityFractureUtilAPI16)
	_ = this
	ActivityFractureUtilAPI16__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ActivityFractureUtilAPI16__s_getInstance_0() int64 {
	ActivityFractureUtilAPI16__clinit()
	return ActivityFractureUtilAPI16__sget_instance16()
	return 0
	return 0
}
func ActivityFractureUtilAPI16__m_setFullScreen_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	var l_decorView int64 = jm_getDecorView_0(jm_getWindow_0(l_activity))
	_ = l_decorView
	if (jexc != 0) {
		return 0
	}
	var l_visibility int64 = ((View__sget_SYSTEM_UI_FLAG_HIDE_NAVIGATION() | View__sget_SYSTEM_UI_FLAG_FULLSCREEN()))
	_ = l_visibility
	jm_setSystemUiVisibility_1__hI(l_decorView, l_visibility)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

