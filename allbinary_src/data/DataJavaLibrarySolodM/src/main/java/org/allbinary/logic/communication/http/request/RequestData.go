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
// jclass RequestData extends Object
var RequestData__sinit int64 = 0
var RequestData__sv_REQUEST int64 = 0
func RequestData__sget_REQUEST() int64 {
	RequestData__clinit()
	return RequestData__sv_REQUEST
	return 0
}
func RequestData__sset_REQUEST(v int64) int64 {
	RequestData__clinit()
	RequestData__sv_REQUEST = v
	return v
	return 0
}
var RequestData__sv_PARAMETER int64 = 0
func RequestData__sget_PARAMETER() int64 {
	RequestData__clinit()
	return RequestData__sv_PARAMETER
	return 0
}
func RequestData__sset_PARAMETER(v int64) int64 {
	RequestData__clinit()
	RequestData__sv_PARAMETER = v
	return v
	return 0
}
var RequestData__sv_VIEWS int64 = 0
func RequestData__sget_VIEWS() int64 {
	RequestData__clinit()
	return RequestData__sv_VIEWS
	return 0
}
func RequestData__sset_VIEWS(v int64) int64 {
	RequestData__clinit()
	RequestData__sv_VIEWS = v
	return v
	return 0
}
var RequestData__sv_VISITORS int64 = 0
func RequestData__sget_VISITORS() int64 {
	RequestData__clinit()
	return RequestData__sv_VISITORS
	return 0
}
func RequestData__sset_VISITORS(v int64) int64 {
	RequestData__clinit()
	RequestData__sv_VISITORS = v
	return v
	return 0
}
func RequestData__clinit() int64 {
	if (RequestData__sinit != 0) {
		return 0
	}
	RequestData__sinit = 1
	Object__clinit()
	RequestData__sv_REQUEST = jr_literal(&jls_9fb33f43cf38, "REQUESTDATA_REQUEST")
	RequestData__sv_PARAMETER = jr_literal(&jls_33a153d3ea7d, "REQUESTDATA_PARAMETER")
	RequestData__sv_VIEWS = jr_literal(&jls_8a891ffaf214, "REQUESTDATA_VIEWS")
	RequestData__sv_VISITORS = jr_literal(&jls_4806f6401638, "REQUESTDATA_VISITORS")
	return 0
	return 0
}
func RequestData__initFields(this int64) int64 {
	return 0
	return 0
}
func RequestData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RequestData__initFields(this)
	return 0
	return 0
}
func RequestData__new_0() int64 {
	RequestData__clinit()
	var this int64 = jnew(jcid_RequestData, jsize_RequestData)
	_ = this
	RequestData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_9fb33f43cf38 int64 = 0
var jls_33a153d3ea7d int64 = 0
var jls_8a891ffaf214 int64 = 0
var jls_4806f6401638 int64 = 0

