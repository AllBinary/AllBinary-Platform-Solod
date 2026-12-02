// Generated Code Do Not Modify
// jpackage org.allbinary.game.input
// jclass ActivityFractureControllerUtilFactory extends Object
var ActivityFractureControllerUtilFactory__sinit int64 = 0
func ActivityFractureControllerUtilFactory__clinit() int64 {
	if (ActivityFractureControllerUtilFactory__sinit != 0) {
		return 0
	}
	ActivityFractureControllerUtilFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ActivityFractureControllerUtilFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func ActivityFractureControllerUtilFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ActivityFractureControllerUtilFactory__initFields(this)
	return 0
}
func ActivityFractureControllerUtilFactory__new_0() int64 {
	ActivityFractureControllerUtilFactory__clinit()
	var this int64 = jnew(jcid_ActivityFractureControllerUtilFactory, jsize_ActivityFractureControllerUtilFactory)
	_ = this
	ActivityFractureControllerUtilFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ActivityFractureControllerUtilFactory__s_getInstance_0() int64 {
	ActivityFractureControllerUtilFactory__clinit()
	var l_SDK_VERSION int64 = jm_getVersion_0(AndroidInfoFactory__s_getInstance_0())
	_ = l_SDK_VERSION
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_SDK_VERSION <= 8))) {
		return AndroidAPI1KeyFactory__s_getInstance_0()
	} else if jt(jb((l_SDK_VERSION <= 11))) {
		return AndroidAPI9KeyFactory__s_getInstance_0()
	} else {
		return AndroidAPI12KeyFactory__s_getAPI12Instance_0()
	}
	return 0
	return 0
}

