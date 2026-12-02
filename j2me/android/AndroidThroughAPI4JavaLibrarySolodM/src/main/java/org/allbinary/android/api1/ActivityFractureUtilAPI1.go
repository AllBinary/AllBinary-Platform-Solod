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
// jpackage org.allbinary.android.api1
// jclass ActivityFractureUtilAPI1 extends ActivityFractureUtil
var ActivityFractureUtilAPI1__sinit int64 = 0
var ActivityFractureUtilAPI1__sv_instance int64 = 0
func ActivityFractureUtilAPI1__sget_instance() int64 {
	ActivityFractureUtilAPI1__clinit()
	return ActivityFractureUtilAPI1__sv_instance
	return 0
}
func ActivityFractureUtilAPI1__sset_instance(v int64) int64 {
	ActivityFractureUtilAPI1__clinit()
	ActivityFractureUtilAPI1__sv_instance = v
	return v
	return 0
}
func ActivityFractureUtilAPI1__clinit() int64 {
	if (ActivityFractureUtilAPI1__sinit != 0) {
		return 0
	}
	ActivityFractureUtilAPI1__sinit = 1
	ActivityFractureUtil__clinit()
	ActivityFractureUtilAPI1__sv_instance = ActivityFractureUtilAPI1__new_0()
	return 0
	return 0
}
func ActivityFractureUtilAPI1__initFields(this int64) int64 {
	return 0
	return 0
}
func ActivityFractureUtilAPI1__init_0(this int64) int64 {
	ActivityFractureUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ActivityFractureUtilAPI1__initFields(this)
	return 0
}
func ActivityFractureUtilAPI1__new_0() int64 {
	ActivityFractureUtilAPI1__clinit()
	var this int64 = jnew(jcid_ActivityFractureUtilAPI1, jsize_ActivityFractureUtilAPI1)
	_ = this
	ActivityFractureUtilAPI1__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ActivityFractureUtilAPI1__s_getInstance_0() int64 {
	ActivityFractureUtilAPI1__clinit()
	return ActivityFractureUtilAPI1__sget_instance()
	return 0
	return 0
}
func ActivityFractureUtilAPI1__m_process_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	return 0
	return 0
}
func ActivityFractureUtilAPI1__m_setFullScreen_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	jm_setFlags_2__hUU(jm_getWindow_0(l_activity), jgetf_FLAG_FULLSCREEN(WindowManager__sget_LayoutParams()), jgetf_FLAG_FULLSCREEN(WindowManager__sget_LayoutParams()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

