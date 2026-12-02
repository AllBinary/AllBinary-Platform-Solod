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
// jpackage org.allbinary.input.automation
// jclass ImageOutputData extends Object
var ImageOutputData__sinit int64 = 0
var ImageOutputData__sv_SAVE_PATH int64 = 0
func ImageOutputData__sget_SAVE_PATH() int64 {
	ImageOutputData__clinit()
	return ImageOutputData__sv_SAVE_PATH
	return 0
}
func ImageOutputData__sset_SAVE_PATH(v int64) int64 {
	ImageOutputData__clinit()
	ImageOutputData__sv_SAVE_PATH = v
	return v
	return 0
}
func ImageOutputData__clinit() int64 {
	if (ImageOutputData__sinit != 0) {
		return 0
	}
	ImageOutputData__sinit = 1
	Object__clinit()
	ImageOutputData__sv_SAVE_PATH = jm_toString_0(jm_appendchar_1__hC(jm_append_1__hS(jm_appendchar_1__hC(jm_append_1__hS(StringMaker__new_0(), System__s_getProperty_1__hS(jr_literal(&jls_89bba3d57767, "user.dir"))), jgetf_SEPARATORCHAR(FilePathData__s_getInstance_0())), jr_literal(&jls_4746a97ac188, "saves")), jgetf_SEPARATORCHAR(FilePathData__s_getInstance_0())))
	return 0
	return 0
}
func ImageOutputData__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageOutputData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageOutputData__initFields(this)
	return 0
	return 0
}
func ImageOutputData__new_0() int64 {
	ImageOutputData__clinit()
	var this int64 = jnew(jcid_ImageOutputData, jsize_ImageOutputData)
	_ = this
	ImageOutputData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_89bba3d57767 int64 = 0
var jls_4746a97ac188 int64 = 0

