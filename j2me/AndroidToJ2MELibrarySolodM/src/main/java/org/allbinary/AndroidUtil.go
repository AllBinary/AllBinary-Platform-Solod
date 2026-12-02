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
// jpackage org.allbinary
// jclass AndroidUtil extends Object
var AndroidUtil__sinit int64 = 0
var AndroidUtil__sv_NULL_ACTIVITY int64 = 0
func AndroidUtil__sget_NULL_ACTIVITY() int64 {
	AndroidUtil__clinit()
	return AndroidUtil__sv_NULL_ACTIVITY
	return 0
}
func AndroidUtil__sset_NULL_ACTIVITY(v int64) int64 {
	AndroidUtil__clinit()
	AndroidUtil__sv_NULL_ACTIVITY = v
	return v
	return 0
}
var AndroidUtil__sv_version int64 = 0
func AndroidUtil__sget_version() int64 {
	AndroidUtil__clinit()
	return AndroidUtil__sv_version
	return 0
}
func AndroidUtil__sset_version(v int64) int64 {
	AndroidUtil__clinit()
	AndroidUtil__sv_version = v
	return v
	return 0
}
func AndroidUtil__clinit() int64 {
	if (AndroidUtil__sinit != 0) {
		return 0
	}
	AndroidUtil__sinit = 1
	Object__clinit()
	AndroidUtil__sv_NULL_ACTIVITY = Activity__new_0()
	AndroidUtil__sv_version = Integer__s_parseInt_1__hU(jgetf_SDK(Build__sget_VERSION()))
	return 0
	return 0
}
func AndroidUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AndroidUtil__initFields(this)
	return 0
}
func AndroidUtil__new_0() int64 {
	AndroidUtil__clinit()
	var this int64 = jnew(jcid_AndroidUtil, jsize_AndroidUtil)
	_ = this
	AndroidUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidUtil__s_isMemoryRestrictive_0() int64 {
	AndroidUtil__clinit()
	if jt(jb((AndroidUtil__sget_version() < 30))) {
		return 1
	}
	return 0
	return 0
	return 0
}
func AndroidUtil__s_isAndroid_0() int64 {
	AndroidUtil__clinit()
	return 1
	return 0
	return 0
}

