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
// jpackage org.allbinary.logic.visual.theme
// jclass ThemeData extends Object
// jfield ThemeData NAME PATH PREVIEW_IMAGE_NAME PREVIEW_IMAGE_PATH
var ThemeData__sinit int64 = 0
var ThemeData__sv_instance int64 = 0
func ThemeData__sget_instance() int64 {
	ThemeData__clinit()
	return ThemeData__sv_instance
	return 0
}
func ThemeData__sset_instance(v int64) int64 {
	ThemeData__clinit()
	ThemeData__sv_instance = v
	return v
	return 0
}
func ThemeData__clinit() int64 {
	if (ThemeData__sinit != 0) {
		return 0
	}
	ThemeData__sinit = 1
	Object__clinit()
	ThemeData__sv_instance = ThemeData__new_0()
	return 0
	return 0
}
func ThemeData__initFields(this int64) int64 {
	ThemeData__uset_NAME(this, jr_literal(&jls_4f5a61d86e53, "THEME_NAME"))
	if (jexc != 0) {
		return 0
	}
	ThemeData__uset_PATH(this, jr_literal(&jls_1799b0420b66, "THEME_PATH"))
	if (jexc != 0) {
		return 0
	}
	ThemeData__uset_PREVIEW_IMAGE_NAME(this, jr_literal(&jls_fac4371ef0c6, "THEME_PREVIEW_IMAGE_NAME"))
	if (jexc != 0) {
		return 0
	}
	ThemeData__uset_PREVIEW_IMAGE_PATH(this, jr_literal(&jls_5fbbf6baaf42, "THEME_PREVIEW_IMAGE_PATH"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeData__s_getInstance_0() int64 {
	ThemeData__clinit()
	return ThemeData__sget_instance()
	return 0
	return 0
}
func ThemeData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemeData__initFields(this)
	return 0
	return 0
}
func ThemeData__new_0() int64 {
	ThemeData__clinit()
	var this int64 = jnew(jcid_ThemeData, jsize_ThemeData)
	_ = this
	ThemeData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_4f5a61d86e53 int64 = 0
var jls_1799b0420b66 int64 = 0
var jls_fac4371ef0c6 int64 = 0
var jls_5fbbf6baaf42 int64 = 0

