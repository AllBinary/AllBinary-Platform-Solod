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
// jpackage org.allbinary.logic.io
// jclass InputTypeData extends Object
// jfield InputTypeData NAME
var InputTypeData__sinit int64 = 0
var InputTypeData__sv_instance int64 = 0
func InputTypeData__sget_instance() int64 {
	InputTypeData__clinit()
	return InputTypeData__sv_instance
	return 0
}
func InputTypeData__sset_instance(v int64) int64 {
	InputTypeData__clinit()
	InputTypeData__sv_instance = v
	return v
	return 0
}
func InputTypeData__clinit() int64 {
	if (InputTypeData__sinit != 0) {
		return 0
	}
	InputTypeData__sinit = 1
	Object__clinit()
	InputTypeData__sv_instance = InputTypeData__new_0()
	return 0
	return 0
}
func InputTypeData__initFields(this int64) int64 {
	InputTypeData__uset_NAME(this, jr_literal(&jls_78f2c18e22e0, "INPUT_TYPE_NAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputTypeData__s_getInstance_0() int64 {
	InputTypeData__clinit()
	return InputTypeData__sget_instance()
	return 0
	return 0
}
func InputTypeData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputTypeData__initFields(this)
	return 0
	return 0
}
func InputTypeData__new_0() int64 {
	InputTypeData__clinit()
	var this int64 = jnew(jcid_InputTypeData, jsize_InputTypeData)
	_ = this
	InputTypeData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_78f2c18e22e0 int64 = 0

