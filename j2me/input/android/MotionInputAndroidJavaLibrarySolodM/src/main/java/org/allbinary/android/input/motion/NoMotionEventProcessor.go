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
// jclass NoMotionEventProcessor extends MotionEventProcessor
var NoMotionEventProcessor__sinit int64 = 0
var NoMotionEventProcessor__sv_SINGLETON int64 = 0
func NoMotionEventProcessor__sget_SINGLETON() int64 {
	NoMotionEventProcessor__clinit()
	return NoMotionEventProcessor__sv_SINGLETON
	return 0
}
func NoMotionEventProcessor__sset_SINGLETON(v int64) int64 {
	NoMotionEventProcessor__clinit()
	NoMotionEventProcessor__sv_SINGLETON = v
	return v
	return 0
}
func NoMotionEventProcessor__clinit() int64 {
	if (NoMotionEventProcessor__sinit != 0) {
		return 0
	}
	NoMotionEventProcessor__sinit = 1
	MotionEventProcessor__clinit()
	NoMotionEventProcessor__sv_SINGLETON = MotionEventProcessor__new_0()
	return 0
	return 0
}
func NoMotionEventProcessor__initFields(this int64) int64 {
	return 0
	return 0
}
func NoMotionEventProcessor__init_0(this int64) int64 {
	MotionEventProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return NoMotionEventProcessor__initFields(this)
	return 0
}
func NoMotionEventProcessor__new_0() int64 {
	NoMotionEventProcessor__clinit()
	var this int64 = jnew(jcid_NoMotionEventProcessor, jsize_NoMotionEventProcessor)
	_ = this
	NoMotionEventProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoMotionEventProcessor__s_getInstance_0() int64 {
	NoMotionEventProcessor__clinit()
	return NoMotionEventProcessor__sget_SINGLETON()
	return 0
	return 0
}

