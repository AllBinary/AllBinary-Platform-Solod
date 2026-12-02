//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jpackage tags
// jclass TagStrings extends Object
// jfield TagStrings DO_START_TAG
var TagStrings__sinit int64 = 0
var TagStrings__sv_instance int64 = 0
func TagStrings__sget_instance() int64 {
	TagStrings__clinit()
	return TagStrings__sv_instance
	return 0
}
func TagStrings__sset_instance(v int64) int64 {
	TagStrings__clinit()
	TagStrings__sv_instance = v
	return v
	return 0
}
func TagStrings__clinit() int64 {
	if (TagStrings__sinit != 0) {
		return 0
	}
	TagStrings__sinit = 1
	Object__clinit()
	TagStrings__sv_instance = TagStrings__new_0()
	return 0
	return 0
}
func TagStrings__initFields(this int64) int64 {
	TagStrings__uset_DO_START_TAG(this, jr_literal(&jls_daaa968240fb, "doStartTag"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TagStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TagStrings__initFields(this)
	return 0
}
func TagStrings__new_0() int64 {
	TagStrings__clinit()
	var this int64 = jnew(jcid_TagStrings, jsize_TagStrings)
	_ = this
	TagStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TagStrings__s_getInstance_0() int64 {
	TagStrings__clinit()
	return TagStrings__sget_instance()
	return 0
	return 0
}
var jls_daaa968240fb int64 = 0

