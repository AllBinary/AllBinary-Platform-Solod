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
// jpackage org.allbinary.logic.visual.transform.template.customizer.widgets.logo
// jclass LogoData extends Object
// jfield LogoData NAME IMAGEPATH IMAGEFILENAME IMAGE
var LogoData__sinit int64 = 0
var LogoData__sv_instance int64 = 0
func LogoData__sget_instance() int64 {
	LogoData__clinit()
	return LogoData__sv_instance
	return 0
}
func LogoData__sset_instance(v int64) int64 {
	LogoData__clinit()
	LogoData__sv_instance = v
	return v
	return 0
}
func LogoData__clinit() int64 {
	if (LogoData__sinit != 0) {
		return 0
	}
	LogoData__sinit = 1
	Object__clinit()
	LogoData__sv_instance = LogoData__new_0()
	return 0
	return 0
}
func LogoData__initFields(this int64) int64 {
	LogoData__uset_NAME(this, jr_literal(&jls_df4b5f782147, "LOGO_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogoData__uset_IMAGEPATH(this, jr_literal(&jls_6a38c709d7e2, "LOGO_IMAGE_PATH"))
	if (jexc != 0) {
		return 0
	}
	LogoData__uset_IMAGEFILENAME(this, jr_literal(&jls_c9027a065310, "LOGO_IMAGE_FILE_NAME"))
	if (jexc != 0) {
		return 0
	}
	LogoData__uset_IMAGE(this, jr_literal(&jls_b877d7e06a20, "LOGO_IMAGE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogoData__s_getInstance_0() int64 {
	LogoData__clinit()
	return LogoData__sget_instance()
	return 0
	return 0
}
func LogoData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogoData__initFields(this)
	return 0
	return 0
}
func LogoData__new_0() int64 {
	LogoData__clinit()
	var this int64 = jnew(jcid_LogoData, jsize_LogoData)
	_ = this
	LogoData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_df4b5f782147 int64 = 0
var jls_6a38c709d7e2 int64 = 0
var jls_c9027a065310 int64 = 0
var jls_b877d7e06a20 int64 = 0

