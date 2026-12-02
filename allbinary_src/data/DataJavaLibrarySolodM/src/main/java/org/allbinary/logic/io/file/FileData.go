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
// jpackage org.allbinary.logic.io.file
// jclass FileData extends Object
// jfield FileData NAME ISFILE ISDIRECTORY ISHIDDEN ISABSOLUTE ROOT_NAME PATH ABSOLUTE_PATH CANONICAL_PATH PARENT MINLEN MAXLEN MAXIMAGEFILESIZE MINIMAGEFILESIZE MAXDOWNLOADABLEFILESIZE MINDOWNLOADABLEFILESIZE
var FileData__sinit int64 = 0
var FileData__sv_instance int64 = 0
func FileData__sget_instance() int64 {
	FileData__clinit()
	return FileData__sv_instance
	return 0
}
func FileData__sset_instance(v int64) int64 {
	FileData__clinit()
	FileData__sv_instance = v
	return v
	return 0
}
func FileData__clinit() int64 {
	if (FileData__sinit != 0) {
		return 0
	}
	FileData__sinit = 1
	Object__clinit()
	FileData__sv_instance = FileData__new_0()
	return 0
	return 0
}
func FileData__initFields(this int64) int64 {
	FileData__uset_NAME(this, jr_literal(&jls_9d9043f82937, "FILE_NAME"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ISFILE(this, jr_literal(&jls_83dcee0ae093, "FILE_ISFILE"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ISDIRECTORY(this, jr_literal(&jls_4c62e951cbeb, "FILE_ISDIRECTORY"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ISHIDDEN(this, jr_literal(&jls_12fa16346700, "FILE_ISHIDDEN"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ISABSOLUTE(this, jr_literal(&jls_d04720766f35, "FILE_ISABSOLUTE"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ROOT_NAME(this, jr_literal(&jls_7ad95e3d3385, "FILE_ROOT_NAME"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_PATH(this, jr_literal(&jls_7130c646c4c9, "FILE_PATH"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_ABSOLUTE_PATH(this, jr_literal(&jls_9b5fb534294b, "FILE_ABSOLUTE_PATH"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_CANONICAL_PATH(this, jr_literal(&jls_9d1bbb4de744, "FILE_CANONICAL_PATH"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_PARENT(this, jr_literal(&jls_3b1b0a12c5d4, "FILE_PARENT"))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MINLEN(this, 1)
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MAXLEN(this, 120)
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MAXIMAGEFILESIZE(this, 1048576)
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MINIMAGEFILESIZE(this, 32)
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MAXDOWNLOADABLEFILESIZE(this, ji((jr_ival(1048576) * 20)))
	if (jexc != 0) {
		return 0
	}
	FileData__uset_MINDOWNLOADABLEFILESIZE(this, 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileData__s_getInstance_0() int64 {
	FileData__clinit()
	return FileData__sget_instance()
	return 0
	return 0
}
func FileData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileData__initFields(this)
	return 0
	return 0
}
func FileData__new_0() int64 {
	FileData__clinit()
	var this int64 = jnew(jcid_FileData, jsize_FileData)
	_ = this
	FileData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_9d9043f82937 int64 = 0
var jls_83dcee0ae093 int64 = 0
var jls_4c62e951cbeb int64 = 0
var jls_12fa16346700 int64 = 0
var jls_d04720766f35 int64 = 0
var jls_7ad95e3d3385 int64 = 0
var jls_7130c646c4c9 int64 = 0
var jls_9b5fb534294b int64 = 0
var jls_9d1bbb4de744 int64 = 0
var jls_3b1b0a12c5d4 int64 = 0

