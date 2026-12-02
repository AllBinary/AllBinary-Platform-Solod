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
// jpackage org.allbinary.logic.visual.transform.template.customizer.includes.globals
// jclass GlobalsData extends Object
var GlobalsData__sinit int64 = 0
var GlobalsData__sv_NAME int64 = 0
func GlobalsData__sget_NAME() int64 {
	GlobalsData__clinit()
	return GlobalsData__sv_NAME
	return 0
}
func GlobalsData__sset_NAME(v int64) int64 {
	GlobalsData__clinit()
	GlobalsData__sv_NAME = v
	return v
	return 0
}
func GlobalsData__clinit() int64 {
	if (GlobalsData__sinit != 0) {
		return 0
	}
	GlobalsData__sinit = 1
	Object__clinit()
	GlobalsData__sv_NAME = jr_literal(&jls_caf5769f9c33, "GLOBALS_NAME")
	return 0
	return 0
}
func GlobalsData__initFields(this int64) int64 {
	return 0
	return 0
}
func GlobalsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GlobalsData__initFields(this)
	return 0
	return 0
}
func GlobalsData__new_0() int64 {
	GlobalsData__clinit()
	var this int64 = jnew(jcid_GlobalsData, jsize_GlobalsData)
	_ = this
	GlobalsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_caf5769f9c33 int64 = 0

