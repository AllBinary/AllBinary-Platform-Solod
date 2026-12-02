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
// jpackage org.allbinary.logic.string
// jclass ServletStrings extends Object
// jfield ServletStrings DOPOST DOGET REQUEST_EXCEPTION
var ServletStrings__sinit int64 = 0
var ServletStrings__sv_instance int64 = 0
func ServletStrings__sget_instance() int64 {
	ServletStrings__clinit()
	return ServletStrings__sv_instance
	return 0
}
func ServletStrings__sset_instance(v int64) int64 {
	ServletStrings__clinit()
	ServletStrings__sv_instance = v
	return v
	return 0
}
func ServletStrings__clinit() int64 {
	if (ServletStrings__sinit != 0) {
		return 0
	}
	ServletStrings__sinit = 1
	Object__clinit()
	ServletStrings__sv_instance = ServletStrings__new_0()
	return 0
	return 0
}
func ServletStrings__initFields(this int64) int64 {
	ServletStrings__uset_DOPOST(this, jr_literal(&jls_5b0d2822dbfc, "doPost"))
	if (jexc != 0) {
		return 0
	}
	ServletStrings__uset_DOGET(this, jr_literal(&jls_ac09f053ee69, "doGet"))
	if (jexc != 0) {
		return 0
	}
	ServletStrings__uset_REQUEST_EXCEPTION(this, jr_literal(&jls_67d30c835239, "Request Failed"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ServletStrings__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ServletStrings__initFields(this)
	return 0
}
func ServletStrings__new_0() int64 {
	ServletStrings__clinit()
	var this int64 = jnew(jcid_ServletStrings, jsize_ServletStrings)
	_ = this
	ServletStrings__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ServletStrings__s_getInstance_0() int64 {
	ServletStrings__clinit()
	return ServletStrings__sget_instance()
	return 0
	return 0
}
var jls_5b0d2822dbfc int64 = 0
var jls_ac09f053ee69 int64 = 0
var jls_67d30c835239 int64 = 0

