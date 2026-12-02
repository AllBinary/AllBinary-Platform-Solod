//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.media.audio.music
// jclass MusicManagerFactory extends Object
var MusicManagerFactory__sinit int64 = 0
func MusicManagerFactory__clinit() int64 {
	if (MusicManagerFactory__sinit != 0) {
		return 0
	}
	MusicManagerFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MusicManagerFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func MusicManagerFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MusicManagerFactory__initFields(this)
	return 0
}
func MusicManagerFactory__new_0() int64 {
	MusicManagerFactory__clinit()
	var this int64 = jnew(jcid_MusicManagerFactory, jsize_MusicManagerFactory)
	_ = this
	MusicManagerFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MusicManagerFactory__s_createMusicManager_1__pO(p_soundList int64) int64 {
	MusicManagerFactory__clinit()
	var l_soundList int64 = p_soundList
	_ = l_soundList
	return MusicManager__new_2(jr_literal(&jls_d72c8c4aaf62, "MusicService"), l_soundList)
	return 0
	return 0
}
var jls_d72c8c4aaf62 int64 = 0

