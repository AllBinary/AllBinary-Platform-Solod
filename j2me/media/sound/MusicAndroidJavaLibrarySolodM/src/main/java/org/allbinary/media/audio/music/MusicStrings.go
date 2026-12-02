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
// jpackage org.allbinary.media.audio.music
// jclass MusicStrings extends Object
// jfield MusicStrings SONG_EXTRA LEFT_VOLUME RIGHT_VOLUME
var MusicStrings__sinit int64 = 0
var MusicStrings__sv_instance int64 = 0
func MusicStrings__sget_instance() int64 {
	MusicStrings__clinit()
	return MusicStrings__sv_instance
	return 0
}
func MusicStrings__sset_instance(v int64) int64 {
	MusicStrings__clinit()
	MusicStrings__sv_instance = v
	return v
	return 0
}
func MusicStrings__clinit() int64 {
	if (MusicStrings__sinit != 0) {
		return 0
	}
	MusicStrings__sinit = 1
	Object__clinit()
	MusicStrings__sv_instance = MusicStrings__new_0()
	return 0
	return 0
}
func MusicStrings__initFields(this int64) int64 {
	MusicStrings__uset_SONG_EXTRA(this, jr_literal(&jls_53564da06067, "SONG"))
	if (jexc != 0) {
		return 0
	}
	MusicStrings__uset_LEFT_VOLUME(this, jr_literal(&jls_4010750a144b, "LEFT_VOLUME"))
	if (jexc != 0) {
		return 0
	}
	MusicStrings__uset_RIGHT_VOLUME(this, jr_literal(&jls_55f8bba37893, "RIGHT_VOLUME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MusicStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MusicStrings__initFields(this)
	return 0
}
func MusicStrings__new_0() int64 {
	MusicStrings__clinit()
	var this int64 = jnew(jcid_MusicStrings, jsize_MusicStrings)
	_ = this
	MusicStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MusicStrings__s_getInstance_0() int64 {
	MusicStrings__clinit()
	return MusicStrings__sget_instance()
	return 0
	return 0
}
var jls_53564da06067 int64 = 0
var jls_4010750a144b int64 = 0
var jls_55f8bba37893 int64 = 0

