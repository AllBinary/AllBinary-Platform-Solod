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
// jpackage org.allbinary.android.api5
// jclass ActivityFractureUtilAPI5 extends ActivityFractureUtilAPI1
// jfield ActivityFractureUtilAPI5 FEATURE_TOUCHSCREEN_MULTITOUCH FEATURE_TOUCHSCREEN FEATURE_TOUCHSCREEN_MULTITOUCH_DISTINCT
var ActivityFractureUtilAPI5__sinit int64 = 0
var ActivityFractureUtilAPI5__sv_instance5 int64 = 0
func ActivityFractureUtilAPI5__sget_instance5() int64 {
	ActivityFractureUtilAPI5__clinit()
	return ActivityFractureUtilAPI5__sv_instance5
	return 0
}
func ActivityFractureUtilAPI5__sset_instance5(v int64) int64 {
	ActivityFractureUtilAPI5__clinit()
	ActivityFractureUtilAPI5__sv_instance5 = v
	return v
	return 0
}
func ActivityFractureUtilAPI5__clinit() int64 {
	if (ActivityFractureUtilAPI5__sinit != 0) {
		return 0
	}
	ActivityFractureUtilAPI5__sinit = 1
	ActivityFractureUtilAPI1__clinit()
	ActivityFractureUtilAPI5__sv_instance5 = ActivityFractureUtilAPI5__new_0()
	return 0
	return 0
}
func ActivityFractureUtilAPI5__initFields(this int64) int64 {
	ActivityFractureUtilAPI5__uset_FEATURE_TOUCHSCREEN_MULTITOUCH(this, jr_literal(&jls_6c60f87e3114, "android.hardware.touchscreen.multitouch"))
	if (jexc != 0) {
		return 0
	}
	ActivityFractureUtilAPI5__uset_FEATURE_TOUCHSCREEN(this, jr_literal(&jls_fe35fd1b1b50, "android.hardware.touchscreen"))
	if (jexc != 0) {
		return 0
	}
	ActivityFractureUtilAPI5__uset_FEATURE_TOUCHSCREEN_MULTITOUCH_DISTINCT(this, jr_literal(&jls_92f69cf7f3d5, "android.hardware.touchscreen.multitouch.distinct"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ActivityFractureUtilAPI5__init_0(this int64) int64 {
	ActivityFractureUtilAPI1__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ActivityFractureUtilAPI5__initFields(this)
	return 0
}
func ActivityFractureUtilAPI5__new_0() int64 {
	ActivityFractureUtilAPI5__clinit()
	var this int64 = jnew(jcid_ActivityFractureUtilAPI5, jsize_ActivityFractureUtilAPI5)
	_ = this
	ActivityFractureUtilAPI5__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ActivityFractureUtilAPI5__s_getInstance_0() int64 {
	ActivityFractureUtilAPI5__clinit()
	return ActivityFractureUtilAPI5__sget_instance5()
	return 0
	return 0
}
func ActivityFractureUtilAPI5__m_process_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	var l_touchScreenFactory int64 = TouchScreenFactory__s_getInstance_0()
	_ = l_touchScreenFactory
	if (jexc != 0) {
		return 0
	}
	var l_touchScreenTypeFactory int64 = TouchScreenTypeFactory__s_getInstance_0()
	_ = l_touchScreenTypeFactory
	if (jexc != 0) {
		return 0
	}
	jm_setTouch_1__hZ(l_touchScreenFactory, jm_isTouch_1__hO(this, l_activity))
	if (jexc != 0) {
		return 0
	}
	jm_setMultiTouch_1__hZ(l_touchScreenFactory, jm_isMultiTouch_1__hO(this, l_activity))
	if (jexc != 0) {
		return 0
	}
	jm_setMultiTouchDistinct_1__hZ(l_touchScreenFactory, jm_isMultiTouchDistinct_1__hO(this, l_activity))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hO(l_touchScreenTypeFactory, l_activity)
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__s_put_3__hSOS(jm_toString_0(l_touchScreenFactory), this, jgetf_PROCESS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ActivityFractureUtilAPI5__m_isTouch_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	return jm_isFeature_2__hOS(this, l_activity, ActivityFractureUtilAPI5__uget_FEATURE_TOUCHSCREEN(this))
	return 0
	return 0
}
func ActivityFractureUtilAPI5__m_isMultiTouch_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	return jm_isFeature_2__hOS(this, l_activity, ActivityFractureUtilAPI5__uget_FEATURE_TOUCHSCREEN_MULTITOUCH(this))
	return 0
	return 0
}
func ActivityFractureUtilAPI5__m_isMultiTouchDistinct_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	return jm_isFeature_2__hOS(this, l_activity, ActivityFractureUtilAPI5__uget_FEATURE_TOUCHSCREEN_MULTITOUCH_DISTINCT(this))
	return 0
	return 0
}
func ActivityFractureUtilAPI5__m_isFeature_2__pOS(this int64, p_activity int64, p_property int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	var l_property int64 = p_property
	_ = l_property
	return jm_hasSystemFeature_1__hS(jm_getPackageManager_0(l_activity), l_property)
	return 0
	return 0
}
var jls_6c60f87e3114 int64 = 0
var jls_fe35fd1b1b50 int64 = 0
var jls_92f69cf7f3d5 int64 = 0

