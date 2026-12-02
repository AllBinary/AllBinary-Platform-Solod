//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.logic.io.file.directory
// jclass TrackedStrings extends Object
// jfield TrackedStrings TARGET_PATH_WINDOWS TARGET_PATH_UNIX HTML_TEMP APPLICATION APP GIT_COMMAND CHANGE_DIRECTORY_OPTION LIST_FILES_COMMAND ERROR_UNMATCH_OPTION PATHSPEC_SEPARATOR SEP_BY_NULL_CHAR_INSTEAD_OF_NEW_LINE
var TrackedStrings__sinit int64 = 0
var TrackedStrings__sv_instance int64 = 0
func TrackedStrings__sget_instance() int64 {
	TrackedStrings__clinit()
	return TrackedStrings__sv_instance
	return 0
}
func TrackedStrings__sset_instance(v int64) int64 {
	TrackedStrings__clinit()
	TrackedStrings__sv_instance = v
	return v
	return 0
}
func TrackedStrings__clinit() int64 {
	if (TrackedStrings__sinit != 0) {
		return 0
	}
	TrackedStrings__sinit = 1
	Object__clinit()
	TrackedStrings__sv_instance = TrackedStrings__new_0()
	return 0
	return 0
}
func TrackedStrings__initFields(this int64) int64 {
	TrackedStrings__uset_TARGET_PATH_WINDOWS(this, jr_literal(&jls_9571048bace0, "\\target\\"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_TARGET_PATH_UNIX(this, jr_literal(&jls_a8eafb162fbd, "/target/"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_HTML_TEMP(this, jr_literal(&jls_f5b760b90ee1, "HTMLTemp"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_APPLICATION(this, jr_literal(&jls_629299debe6e, "Application"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_APP(this, jr_literal(&jls_4f3df9e446a4, "\\app"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_GIT_COMMAND(this, jr_literal(&jls_40881a86fb72, "git"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_CHANGE_DIRECTORY_OPTION(this, jr_literal(&jls_edf007b1947a, "-C"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_LIST_FILES_COMMAND(this, jr_literal(&jls_9dd88fd2431d, "ls-files"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_ERROR_UNMATCH_OPTION(this, jr_literal(&jls_e7d8f546a922, "--error-unmatch"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_PATHSPEC_SEPARATOR(this, jr_literal(&jls_bb3297e74573, "--"))
	if (jexc != 0) {
		return 0
	}
	TrackedStrings__uset_SEP_BY_NULL_CHAR_INSTEAD_OF_NEW_LINE(this, jr_literal(&jls_36e567e2fb64, "-z"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TrackedStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TrackedStrings__initFields(this)
	return 0
}
func TrackedStrings__new_0() int64 {
	TrackedStrings__clinit()
	var this int64 = jnew(jcid_TrackedStrings, jsize_TrackedStrings)
	_ = this
	TrackedStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TrackedStrings__s_getInstance_0() int64 {
	TrackedStrings__clinit()
	return TrackedStrings__sget_instance()
	return 0
	return 0
}
var jls_9571048bace0 int64 = 0
var jls_a8eafb162fbd int64 = 0
var jls_f5b760b90ee1 int64 = 0
var jls_629299debe6e int64 = 0
var jls_4f3df9e446a4 int64 = 0
var jls_40881a86fb72 int64 = 0
var jls_edf007b1947a int64 = 0
var jls_9dd88fd2431d int64 = 0
var jls_e7d8f546a922 int64 = 0
var jls_bb3297e74573 int64 = 0
var jls_36e567e2fb64 int64 = 0

