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
// jpackage org.allbinary.logic.communication.http
// jclass AcceptableResponseFactory extends Object
// jfield AcceptableResponseFactory HTML WML VXML
var AcceptableResponseFactory__sinit int64 = 0
var AcceptableResponseFactory__sv_instance int64 = 0
func AcceptableResponseFactory__sget_instance() int64 {
	AcceptableResponseFactory__clinit()
	return AcceptableResponseFactory__sv_instance
	return 0
}
func AcceptableResponseFactory__sset_instance(v int64) int64 {
	AcceptableResponseFactory__clinit()
	AcceptableResponseFactory__sv_instance = v
	return v
	return 0
}
func AcceptableResponseFactory__clinit() int64 {
	if (AcceptableResponseFactory__sinit != 0) {
		return 0
	}
	AcceptableResponseFactory__sinit = 1
	Object__clinit()
	AcceptableResponseFactory__sv_instance = AcceptableResponseFactory__new_0()
	return 0
	return 0
}
func AcceptableResponseFactory__initFields(this int64) int64 {
	AcceptableResponseFactory__uset_HTML(this, AcceptableResponse__new_3(jr_literal(&jls_a25bab693fe8, "text/html"), jr_literal(&jls_810a8187a595, "html"), 0))
	if (jexc != 0) {
		return 0
	}
	AcceptableResponseFactory__uset_WML(this, AcceptableResponse__new_3(jr_literal(&jls_d5010ed8a1e8, "text/wml"), jr_literal(&jls_39ddf7566018, "wml"), 1))
	if (jexc != 0) {
		return 0
	}
	AcceptableResponseFactory__uset_VXML(this, AcceptableResponse__new_3(jr_literal(&jls_e5275d696115, "text/vxml"), jr_literal(&jls_7bd722d30204, "vxml"), 2))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponseFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AcceptableResponseFactory__initFields(this)
	return 0
}
func AcceptableResponseFactory__new_0() int64 {
	AcceptableResponseFactory__clinit()
	var this int64 = jnew(jcid_AcceptableResponseFactory, jsize_AcceptableResponseFactory)
	_ = this
	AcceptableResponseFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AcceptableResponseFactory__s_getInstance_0() int64 {
	AcceptableResponseFactory__clinit()
	return AcceptableResponseFactory__sget_instance()
	return 0
	return 0
}
var jls_a25bab693fe8 int64 = 0
var jls_810a8187a595 int64 = 0
var jls_d5010ed8a1e8 int64 = 0
var jls_39ddf7566018 int64 = 0
var jls_e5275d696115 int64 = 0
var jls_7bd722d30204 int64 = 0

