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
// jclass RemoteHighScoresSubmissionProcessorFactory extends Object
var RemoteHighScoresSubmissionProcessorFactory__sinit int64 = 0
var RemoteHighScoresSubmissionProcessorFactory__sv_SINGLETON int64 = 0
func RemoteHighScoresSubmissionProcessorFactory__sget_SINGLETON() int64 {
	RemoteHighScoresSubmissionProcessorFactory__clinit()
	return RemoteHighScoresSubmissionProcessorFactory__sv_SINGLETON
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__sset_SINGLETON(v int64) int64 {
	RemoteHighScoresSubmissionProcessorFactory__clinit()
	RemoteHighScoresSubmissionProcessorFactory__sv_SINGLETON = v
	return v
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__clinit() int64 {
	if (RemoteHighScoresSubmissionProcessorFactory__sinit != 0) {
		return 0
	}
	RemoteHighScoresSubmissionProcessorFactory__sinit = 1
	Object__clinit()
	RemoteHighScoresSubmissionProcessorFactory__sv_SINGLETON = RemoteHighScoresSubmissionProcessor__new_0()
	return 0
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return RemoteHighScoresSubmissionProcessorFactory__initFields(this)
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__new_0() int64 {
	RemoteHighScoresSubmissionProcessorFactory__clinit()
	var this int64 = jnew(jcid_RemoteHighScoresSubmissionProcessorFactory, jsize_RemoteHighScoresSubmissionProcessorFactory)
	_ = this
	RemoteHighScoresSubmissionProcessorFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RemoteHighScoresSubmissionProcessorFactory__s_getInstance_0() int64 {
	RemoteHighScoresSubmissionProcessorFactory__clinit()
	return RemoteHighScoresSubmissionProcessorFactory__sget_SINGLETON()
	return 0
	return 0
}

