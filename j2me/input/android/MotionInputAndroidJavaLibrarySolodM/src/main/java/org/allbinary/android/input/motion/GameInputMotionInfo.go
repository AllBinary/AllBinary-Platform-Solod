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
// jclass GameInputMotionInfo extends Object
// jfield GameInputMotionInfo MAX_API MAX_POINTERS
var GameInputMotionInfo__sinit int64 = 0
func GameInputMotionInfo__clinit() int64 {
	if (GameInputMotionInfo__sinit != 0) {
		return 0
	}
	GameInputMotionInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func GameInputMotionInfo__initFields(this int64) int64 {
	return 0
	return 0
}
func GameInputMotionInfo__init_2(this int64, p_maxApi int64, p_maxPointers int64) int64 {
	var l_maxApi int64 = p_maxApi
	_ = l_maxApi
	var l_maxPointers int64 = p_maxPointers
	_ = l_maxPointers
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GameInputMotionInfo__initFields(this)
	GameInputMotionInfo__uset_MAX_API(this, l_maxApi)
	GameInputMotionInfo__uset_MAX_POINTERS(this, l_maxPointers)
	return 0
	return 0
}
func GameInputMotionInfo__new_2(p_maxApi int64, p_maxPointers int64) int64 {
	GameInputMotionInfo__clinit()
	var this int64 = jnew(jcid_GameInputMotionInfo, jsize_GameInputMotionInfo)
	_ = this
	GameInputMotionInfo__init_2(this, p_maxApi, p_maxPointers)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

