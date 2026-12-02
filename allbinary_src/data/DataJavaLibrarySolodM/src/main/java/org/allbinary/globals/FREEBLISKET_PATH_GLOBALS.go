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
// jclass FREEBLISKET_PATH_GLOBALS extends Object
// jfield FREEBLISKET_PATH_GLOBALS INSTALLPATH XSLPATH TEMPLATEPATH STYLEPATH THEMEPATH DBINITPATH LINEDATAPATH CONFIGURATIONPATH USERCONFIGURATIONPATH CONTEXTCONFIGURATIONPATH LICENSEERRORPAGE ERRORPAGE
var FREEBLISKET_PATH_GLOBALS__sinit int64 = 0
var FREEBLISKET_PATH_GLOBALS__sv_instance int64 = 0
func FREEBLISKET_PATH_GLOBALS__sget_instance() int64 {
	FREEBLISKET_PATH_GLOBALS__clinit()
	return FREEBLISKET_PATH_GLOBALS__sv_instance
	return 0
}
func FREEBLISKET_PATH_GLOBALS__sset_instance(v int64) int64 {
	FREEBLISKET_PATH_GLOBALS__clinit()
	FREEBLISKET_PATH_GLOBALS__sv_instance = v
	return v
	return 0
}
func FREEBLISKET_PATH_GLOBALS__clinit() int64 {
	if (FREEBLISKET_PATH_GLOBALS__sinit != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__sinit = 1
	Object__clinit()
	FREEBLISKET_PATH_GLOBALS__sv_instance = FREEBLISKET_PATH_GLOBALS__new_0()
	return 0
	return 0
}
func FREEBLISKET_PATH_GLOBALS__initFields(this int64) int64 {
	FREEBLISKET_PATH_GLOBALS__uset_TEMPLATEPATH(this, jr_concat(jr_literal(&jls_9a739449df02, "template"), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_STYLEPATH(this, jr_concat(jr_concat(FREEBLISKET_PATH_GLOBALS__uget_TEMPLATEPATH(this), jr_literal(&jls_4ab9cfe1a74d, "style")), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_THEMEPATH(this, jr_concat(jr_concat(FREEBLISKET_PATH_GLOBALS__uget_STYLEPATH(this), jr_literal(&jls_87acc01a0c14, "theme")), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_DBINITPATH(this, jr_concat(jr_concat(jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0()), jr_literal(&jls_d92589190401, "db")), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_LINEDATAPATH(this, jr_concat(jr_concat(jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0()), jr_literal(&jls_bfe1b2ed38d5, "lineData")), jgetf_SEPARATOR(AbPathData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_LICENSEERRORPAGE(this, jr_literal(&jls_9471772b9f3d, "LicensingError.jsp"))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_ERRORPAGE(this, jr_literal(&jls_4236664ad8c0, "Error.jsp"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FREEBLISKET_PATH_GLOBALS__s_getInstance_0() int64 {
	FREEBLISKET_PATH_GLOBALS__clinit()
	return FREEBLISKET_PATH_GLOBALS__sget_instance()
	return 0
	return 0
}
func FREEBLISKET_PATH_GLOBALS__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_64c129b5e494, "install"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_INSTALLPATH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0396ec3fcbf1, "views"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_XSLPATH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, FREEBLISKET_PATH_GLOBALS__uget_XSLPATH(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c2a1795e4b0d, "configuration"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_CONFIGURATIONPATH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, FREEBLISKET_PATH_GLOBALS__uget_CONFIGURATIONPATH(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fb6d598c9cc9, "user"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_USERCONFIGURATIONPATH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, FREEBLISKET_PATH_GLOBALS__uget_CONFIGURATIONPATH(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7d6e91c214d6, "context"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	FREEBLISKET_PATH_GLOBALS__uset_CONTEXTCONFIGURATIONPATH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FREEBLISKET_PATH_GLOBALS__new_0() int64 {
	FREEBLISKET_PATH_GLOBALS__clinit()
	var this int64 = jnew(jcid_FREEBLISKET_PATH_GLOBALS, jsize_FREEBLISKET_PATH_GLOBALS)
	_ = this
	FREEBLISKET_PATH_GLOBALS__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_9a739449df02 int64 = 0
var jls_4ab9cfe1a74d int64 = 0
var jls_87acc01a0c14 int64 = 0
var jls_d92589190401 int64 = 0
var jls_bfe1b2ed38d5 int64 = 0
var jls_9471772b9f3d int64 = 0
var jls_4236664ad8c0 int64 = 0
var jls_64c129b5e494 int64 = 0
var jls_0396ec3fcbf1 int64 = 0
var jls_c2a1795e4b0d int64 = 0
var jls_fb6d598c9cc9 int64 = 0
var jls_7d6e91c214d6 int64 = 0

