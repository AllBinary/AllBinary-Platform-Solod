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
// jpackage admin.taghelpers
// jclass QuoteRequestHelper extends ModifyTable
// jfield QuoteRequestHelper logUtil weblisketSession storeFrontInterface quoteRequest
var QuoteRequestHelper__sinit int64 = 0
func QuoteRequestHelper__clinit() int64 {
	if (QuoteRequestHelper__sinit != 0) {
		return 0
	}
	QuoteRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func QuoteRequestHelper__initFields(this int64) int64 {
	QuoteRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	QuoteRequestHelper__initFields(this)
	var l_request int64 = jm_getRequest_0(l_pageContext)
	_ = l_request
	if (jexc != 0) {
		return 0
	}
	QuoteRequestHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	QuoteRequestHelper__uset_quoteRequest(this, QuoteRequest__new_2(jm_getUserName_0(QuoteRequestHelper__uget_weblisketSession(this)), l_request))
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		QuoteRequestHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func QuoteRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	QuoteRequestHelper__clinit()
	var this int64 = jnew(jcid_QuoteRequestHelper, jsize_QuoteRequestHelper)
	_ = this
	QuoteRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func QuoteRequestHelper__m_isValid_0(this int64) int64 {
	return jm_isValid_0(QuoteRequestHelper__uget_quoteRequest(this))
	return 0
	return 0
}
func QuoteRequestHelper__m_validationInfo_0(this int64) int64 {
	return jm_validationInfo_0(QuoteRequestHelper__uget_quoteRequest(this))
	return 0
	return 0
}
func QuoteRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_values int64 = jm_toVector_0(QuoteRequestHelper__uget_quoteRequest(this))
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()), l_values)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_addbd29d41d3, "New QuoteRequest Successfully added to the QuoteRequest Table")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_81b54e953c40, "add()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_8849de077c14, "Failed to add QuoteRequest")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(QuoteRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_81b54e953c40, "add()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_values int64 = jm_toHashMap_0(QuoteRequestHelper__uget_quoteRequest(this))
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_update_2__hSO(jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()), jm_getUserName_0(QuoteRequestHelper__uget_quoteRequest(this)), l_values)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_b585aa953616, "New QuoteRequest Successfully updated")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_20be25d159f9, "Failed to update QuoteRequest")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(QuoteRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestHelper__m_delete_0(this int64) int64 {
	return jgetf_NOT_IMPLEMENTED(QuoteRequestHelper__uget_commonStrings(this))
	return 0
	return 0
}
var jls_addbd29d41d3 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_8849de077c14 int64 = 0
var jls_b585aa953616 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_20be25d159f9 int64 = 0

