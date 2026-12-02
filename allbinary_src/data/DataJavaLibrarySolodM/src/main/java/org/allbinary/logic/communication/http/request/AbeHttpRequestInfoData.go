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
// jpackage org.allbinary.logic.communication.http.request
// jclass AbeHttpRequestInfoData extends Object
// jfield AbeHttpRequestInfoData HTTP_USER_AGENT REMOTE_ADDRESS REMOTE_HOST REMOTE_HOST_BY_ADDRESS REMOTE_PORT REQUEST_FILE_PATH
var AbeHttpRequestInfoData__sinit int64 = 0
var AbeHttpRequestInfoData__sv_instance int64 = 0
func AbeHttpRequestInfoData__sget_instance() int64 {
	AbeHttpRequestInfoData__clinit()
	return AbeHttpRequestInfoData__sv_instance
	return 0
}
func AbeHttpRequestInfoData__sset_instance(v int64) int64 {
	AbeHttpRequestInfoData__clinit()
	AbeHttpRequestInfoData__sv_instance = v
	return v
	return 0
}
func AbeHttpRequestInfoData__clinit() int64 {
	if (AbeHttpRequestInfoData__sinit != 0) {
		return 0
	}
	AbeHttpRequestInfoData__sinit = 1
	Object__clinit()
	AbeHttpRequestInfoData__sv_instance = AbeHttpRequestInfoData__new_0()
	return 0
	return 0
}
func AbeHttpRequestInfoData__initFields(this int64) int64 {
	AbeHttpRequestInfoData__uset_HTTP_USER_AGENT(this, jr_literal(&jls_7cc50b3f0be5, "HTTP_USER_AGENT"))
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__uset_REMOTE_ADDRESS(this, jr_literal(&jls_372f3b210398, "REMOTE_ADDRESS"))
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__uset_REMOTE_HOST(this, jr_literal(&jls_87de73715aff, "REMOTE_HOST"))
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__uset_REMOTE_HOST_BY_ADDRESS(this, jr_literal(&jls_ae8dc5df9717, "REMOTE_HOST_BY_ADDRESS"))
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__uset_REMOTE_PORT(this, jr_literal(&jls_ea1f7f3b3e17, "REMOTE_PORT"))
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__uset_REQUEST_FILE_PATH(this, jr_literal(&jls_818c72536f7c, "REQUEST_FILE_PATH"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbeHttpRequestInfoData__s_getInstance_0() int64 {
	AbeHttpRequestInfoData__clinit()
	return AbeHttpRequestInfoData__sget_instance()
	return 0
	return 0
}
func AbeHttpRequestInfoData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbeHttpRequestInfoData__initFields(this)
	return 0
	return 0
}
func AbeHttpRequestInfoData__new_0() int64 {
	AbeHttpRequestInfoData__clinit()
	var this int64 = jnew(jcid_AbeHttpRequestInfoData, jsize_AbeHttpRequestInfoData)
	_ = this
	AbeHttpRequestInfoData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_7cc50b3f0be5 int64 = 0
var jls_372f3b210398 int64 = 0
var jls_87de73715aff int64 = 0
var jls_ae8dc5df9717 int64 = 0
var jls_ea1f7f3b3e17 int64 = 0
var jls_818c72536f7c int64 = 0

