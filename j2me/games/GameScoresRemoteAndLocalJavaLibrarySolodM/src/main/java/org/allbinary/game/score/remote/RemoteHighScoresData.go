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
// jclass RemoteHighScoresData extends Object
// jfield RemoteHighScoresData HIGH_SCORES CUSTOMER_USER_NAME DISPLAY_NAME SCORE GAME_INFO GAME_CONFIGURATION
var RemoteHighScoresData__sinit int64 = 0
var RemoteHighScoresData__sv_SINGLETON int64 = 0
func RemoteHighScoresData__sget_SINGLETON() int64 {
	RemoteHighScoresData__clinit()
	return RemoteHighScoresData__sv_SINGLETON
	return 0
}
func RemoteHighScoresData__sset_SINGLETON(v int64) int64 {
	RemoteHighScoresData__clinit()
	RemoteHighScoresData__sv_SINGLETON = v
	return v
	return 0
}
func RemoteHighScoresData__clinit() int64 {
	if (RemoteHighScoresData__sinit != 0) {
		return 0
	}
	RemoteHighScoresData__sinit = 1
	Object__clinit()
	RemoteHighScoresData__sv_SINGLETON = RemoteHighScoresData__new_0()
	return 0
	return 0
}
func RemoteHighScoresData__initFields(this int64) int64 {
	RemoteHighScoresData__uset_HIGH_SCORES(this, jr_literal(&jls_4200b73a56fb, "HIGH_SCORES"))
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresData__uset_CUSTOMER_USER_NAME(this, jr_literal(&jls_58ee6aa3ada1, "CUSTOMER_USER_NAME"))
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresData__uset_DISPLAY_NAME(this, jr_literal(&jls_7e23b51c2ef3, "DISPLAY_NAME"))
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresData__uset_SCORE(this, jr_literal(&jls_fd4ce13e6a0a, "SCORE"))
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresData__uset_GAME_INFO(this, jr_literal(&jls_a487fcb5d78a, "GAME_INFO"))
	if (jexc != 0) {
		return 0
	}
	RemoteHighScoresData__uset_GAME_CONFIGURATION(this, jr_literal(&jls_fa95752e6eea, "GAME_CONFIGURATION"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RemoteHighScoresData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return RemoteHighScoresData__initFields(this)
	return 0
}
func RemoteHighScoresData__new_0() int64 {
	RemoteHighScoresData__clinit()
	var this int64 = jnew(jcid_RemoteHighScoresData, jsize_RemoteHighScoresData)
	_ = this
	RemoteHighScoresData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RemoteHighScoresData__s_getInstance_0() int64 {
	RemoteHighScoresData__clinit()
	return RemoteHighScoresData__sget_SINGLETON()
	return 0
	return 0
}
var jls_4200b73a56fb int64 = 0
var jls_58ee6aa3ada1 int64 = 0
var jls_7e23b51c2ef3 int64 = 0
var jls_fd4ce13e6a0a int64 = 0
var jls_a487fcb5d78a int64 = 0
var jls_fa95752e6eea int64 = 0

