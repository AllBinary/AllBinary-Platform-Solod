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
// jpackage org.allbinary.business.quoterequest
// jclass QuoteRequestData extends Object
// jfield QuoteRequestData ID PROJECT_INFO CUSTOMER_COMMENTS BUDGET TIMEFRAME COMMENTS
var QuoteRequestData__sinit int64 = 0
var QuoteRequestData__sv_instance int64 = 0
func QuoteRequestData__sget_instance() int64 {
	QuoteRequestData__clinit()
	return QuoteRequestData__sv_instance
	return 0
}
func QuoteRequestData__sset_instance(v int64) int64 {
	QuoteRequestData__clinit()
	QuoteRequestData__sv_instance = v
	return v
	return 0
}
func QuoteRequestData__clinit() int64 {
	if (QuoteRequestData__sinit != 0) {
		return 0
	}
	QuoteRequestData__sinit = 1
	Object__clinit()
	QuoteRequestData__sv_instance = QuoteRequestData__new_0()
	return 0
	return 0
}
func QuoteRequestData__initFields(this int64) int64 {
	QuoteRequestData__uset_ID(this, jr_literal(&jls_51dd5eec1dc5, "QUOTEREQUEST_ID"))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__uset_PROJECT_INFO(this, jr_literal(&jls_adfa07a47436, "QUOTEREQUEST_PROJECT_INFO"))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__uset_CUSTOMER_COMMENTS(this, jr_literal(&jls_859628a6bb4d, "QUOTEREQUEST_CUSTOMER_COMMENTS"))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__uset_BUDGET(this, jr_literal(&jls_1b813d8b1d75, "QUOTEREQUEST_BUDGET"))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__uset_TIMEFRAME(this, jr_literal(&jls_67307e98d496, "QUOTEREQUEST_TIMEFRAME"))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__uset_COMMENTS(this, jr_literal(&jls_a773ed7f2a5e, "QUOTEREQUEST_COMMENTS"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestData__s_getInstance_0() int64 {
	QuoteRequestData__clinit()
	return QuoteRequestData__sget_instance()
	return 0
	return 0
}
func QuoteRequestData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	QuoteRequestData__initFields(this)
	return 0
	return 0
}
func QuoteRequestData__new_0() int64 {
	QuoteRequestData__clinit()
	var this int64 = jnew(jcid_QuoteRequestData, jsize_QuoteRequestData)
	_ = this
	QuoteRequestData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_51dd5eec1dc5 int64 = 0
var jls_adfa07a47436 int64 = 0
var jls_859628a6bb4d int64 = 0
var jls_1b813d8b1d75 int64 = 0
var jls_67307e98d496 int64 = 0
var jls_a773ed7f2a5e int64 = 0

