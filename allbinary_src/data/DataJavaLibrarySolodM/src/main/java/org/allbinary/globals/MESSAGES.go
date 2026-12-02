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
// jpackage org.allbinary.globals
// jclass MESSAGES extends Object
var MESSAGES__sinit int64 = 0
var MESSAGES__sv_CONTACTADMIN int64 = 0
func MESSAGES__sget_CONTACTADMIN() int64 {
	MESSAGES__clinit()
	return MESSAGES__sv_CONTACTADMIN
	return 0
}
func MESSAGES__sset_CONTACTADMIN(v int64) int64 {
	MESSAGES__clinit()
	MESSAGES__sv_CONTACTADMIN = v
	return v
	return 0
}
func MESSAGES__clinit() int64 {
	if (MESSAGES__sinit != 0) {
		return 0
	}
	MESSAGES__sinit = 1
	Object__clinit()
	MESSAGES__sv_CONTACTADMIN = jr_literal(&jls_763f9dc7c08d, "Please contact the administrator.")
	return 0
	return 0
}
func MESSAGES__initFields(this int64) int64 {
	return 0
	return 0
}
func MESSAGES__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MESSAGES__initFields(this)
	return 0
	return 0
}
func MESSAGES__new_0() int64 {
	MESSAGES__clinit()
	var this int64 = jnew(jcid_MESSAGES, jsize_MESSAGES)
	_ = this
	MESSAGES__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_763f9dc7c08d int64 = 0

