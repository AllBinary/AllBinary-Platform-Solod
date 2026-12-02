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
// jpackage org.allbinary.graphics.j2me
// jclass StatusFactory extends Object
// jfield StatusFactory logUtil SETSTATUS STATUS_LABEL
var StatusFactory__sinit int64 = 0
var StatusFactory__sv_instance int64 = 0
func StatusFactory__sget_instance() int64 {
	StatusFactory__clinit()
	return StatusFactory__sv_instance
	return 0
}
func StatusFactory__sset_instance(v int64) int64 {
	StatusFactory__clinit()
	StatusFactory__sv_instance = v
	return v
	return 0
}
func StatusFactory__clinit() int64 {
	if (StatusFactory__sinit != 0) {
		return 0
	}
	StatusFactory__sinit = 1
	Object__clinit()
	StatusFactory__sv_instance = StatusFactory__new_0()
	return 0
	return 0
}
func StatusFactory__initFields(this int64) int64 {
	StatusFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StatusFactory__uset_SETSTATUS(this, jr_literal(&jls_b110efb61fc2, "setStatus"))
	if (jexc != 0) {
		return 0
	}
	StatusFactory__uset_STATUS_LABEL(this, jr_literal(&jls_33f6bc8443d6, "Status: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StatusFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return StatusFactory__initFields(this)
	return 0
}
func StatusFactory__new_0() int64 {
	StatusFactory__clinit()
	var this int64 = jnew(jcid_StatusFactory, jsize_StatusFactory)
	_ = this
	StatusFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StatusFactory__s_getInstance_0() int64 {
	StatusFactory__clinit()
	return StatusFactory__sget_instance()
	return 0
	return 0
}
func StatusFactory__m_setStatusNoLog_1__pS(this int64, p_status int64) int64 {
	var l_status int64 = p_status
	_ = l_status
	jm_setText_1__hS(MyFrame__sget_statusJLabel(), l_status)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StatusFactory__m_setStatus_1__pS(this int64, p_status int64) int64 {
	var l_status int64 = p_status
	_ = l_status
	jm_setStatusNoLog_1__hS(this, l_status)
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(StatusFactory__uget_logUtil(this), jr_concat(StatusFactory__uget_STATUS_LABEL(this), l_status), this, StatusFactory__uget_SETSTATUS(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b110efb61fc2 int64 = 0
var jls_33f6bc8443d6 int64 = 0

