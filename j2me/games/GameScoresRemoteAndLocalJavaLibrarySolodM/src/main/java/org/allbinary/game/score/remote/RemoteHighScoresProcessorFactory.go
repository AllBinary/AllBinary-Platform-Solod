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
// jpackage org.allbinary.game.score.remote
// jclass RemoteHighScoresProcessorFactory extends Object
var RemoteHighScoresProcessorFactory__sinit int64 = 0
var RemoteHighScoresProcessorFactory__sv_SINGLETON int64 = 0
func RemoteHighScoresProcessorFactory__sget_SINGLETON() int64 {
	RemoteHighScoresProcessorFactory__clinit()
	return RemoteHighScoresProcessorFactory__sv_SINGLETON
	return 0
}
func RemoteHighScoresProcessorFactory__sset_SINGLETON(v int64) int64 {
	RemoteHighScoresProcessorFactory__clinit()
	RemoteHighScoresProcessorFactory__sv_SINGLETON = v
	return v
	return 0
}
func RemoteHighScoresProcessorFactory__clinit() int64 {
	if (RemoteHighScoresProcessorFactory__sinit != 0) {
		return 0
	}
	RemoteHighScoresProcessorFactory__sinit = 1
	Object__clinit()
	RemoteHighScoresProcessorFactory__sv_SINGLETON = RemoteHighScoresProcessor__new_0()
	return 0
	return 0
}
func RemoteHighScoresProcessorFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func RemoteHighScoresProcessorFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return RemoteHighScoresProcessorFactory__initFields(this)
	return 0
}
func RemoteHighScoresProcessorFactory__new_0() int64 {
	RemoteHighScoresProcessorFactory__clinit()
	var this int64 = jnew(jcid_RemoteHighScoresProcessorFactory, jsize_RemoteHighScoresProcessorFactory)
	_ = this
	RemoteHighScoresProcessorFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RemoteHighScoresProcessorFactory__s_getInstance_0() int64 {
	RemoteHighScoresProcessorFactory__clinit()
	return RemoteHighScoresProcessorFactory__sget_SINGLETON()
	return 0
	return 0
}

