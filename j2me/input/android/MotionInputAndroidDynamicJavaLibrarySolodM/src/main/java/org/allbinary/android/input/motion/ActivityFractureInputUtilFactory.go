//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2009 AllBinary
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
// jpackage org.allbinary.android.input.motion
// jclass ActivityFractureInputUtilFactory extends Object
var ActivityFractureInputUtilFactory__sinit int64 = 0
func ActivityFractureInputUtilFactory__clinit() int64 {
	if (ActivityFractureInputUtilFactory__sinit != 0) {
		return 0
	}
	ActivityFractureInputUtilFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ActivityFractureInputUtilFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ActivityFractureInputUtilFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ActivityFractureInputUtilFactory__initFields(this)
	return 0
}
func ActivityFractureInputUtilFactory__new_0() int64 {
	ActivityFractureInputUtilFactory__clinit()
	var this int64 = jnew(jcid_ActivityFractureInputUtilFactory, jsize_ActivityFractureInputUtilFactory)
	_ = this
	ActivityFractureInputUtilFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ActivityFractureInputUtilFactory__s_getInstance_0() int64 {
	ActivityFractureInputUtilFactory__clinit()
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_SDK_VERSION <= 4))) {
		return ActivityFractureUtilAPI1__s_getInstance_0()
	} else if jt(jb((l_SDK_VERSION <= 15))) {
		return ActivityFractureUtilAPI5__s_getInstance_0()
	} else if jt(jb((l_SDK_VERSION <= 16))) {
		return ActivityFractureUtilAPI16__s_getInstance_0()
	} else {
		return ActivityFractureUtilAPI19__s_getInstance_0()
	}
	return 0
	return 0
}

