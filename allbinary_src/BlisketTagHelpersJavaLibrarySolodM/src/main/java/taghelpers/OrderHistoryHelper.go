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
// jpackage taghelpers
// jclass OrderHistoryHelper extends TagHelper
// jfield OrderHistoryHelper logUtil weblisketSession storeFrontInterface propertiesHashMap pageContext request streetAddress id groupId status newStatus
var OrderHistoryHelper__sinit int64 = 0
func OrderHistoryHelper__clinit() int64 {
	if (OrderHistoryHelper__sinit != 0) {
		return 0
	}
	OrderHistoryHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func OrderHistoryHelper__initFields(this int64) int64 {
	OrderHistoryHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryHelper__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryHelper__initFields(this)
	OrderHistoryHelper__uset_propertiesHashMap(this, l_propertiesHashMap)
	OrderHistoryHelper__uset_pageContext(this, l_pageContext)
	OrderHistoryHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	OrderHistoryHelper__uset_newStatus(this, jm_get_1__hS(l_propertiesHashMap, OrderHistoryData__sget_STATUS()))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		OrderHistoryHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryHelper__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	OrderHistoryHelper__clinit()
	var this int64 = jnew(jcid_OrderHistoryHelper, jsize_OrderHistoryHelper)
	_ = this
	OrderHistoryHelper__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryHelper__m_getFormData_0(this int64) int64 {
	OrderHistoryHelper__uset_id(this, jm_getParameter_1__hS(OrderHistoryHelper__uget_request(this), OrderData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryHelper__uset_groupId(this, jm_getParameter_1__hS(OrderHistoryHelper__uget_request(this), ShippingMethodData__sget_GROUP()))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((OrderHistoryHelper__uget_newStatus(this) == 0))) {
		OrderHistoryHelper__uset_newStatus(this, jm_getParameter_1__hS(OrderHistoryHelper__uget_request(this), OrderHistoryData__sget_STATUS()))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func OrderHistoryHelper__m_setOrderStatus_0(this int64) int64 {
	for {
		var l_success int64 = jr_concat(jr_literal(&jls_0dc0e24062f1, "Status successfully set to: "), OrderHistoryHelper__uget_status(this))
		_ = l_success
		var l_orderReviewInterface int64 = OrderHistoryFactory__s_getInstance_1__hS(OrderHistoryHelper__uget_id(this))
		_ = l_orderReviewInterface
		if (jexc != 0) {
			break
		}
		var l_status int64 = jm_getStatus_0(l_orderReviewInterface)
		_ = l_status
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_CANCELLED()) == 0))) {
			return jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), OrderHistoryHelper__uget_id(this)), jr_literal(&jls_cf161e988436, " Already Cancelled<br/>"))
		} else if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_SHIPPED()) == 0))) {
			return jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), OrderHistoryHelper__uget_id(this)), jr_literal(&jls_26c669d1a945, " Already Shipped. You can't cancel a shipped order.<br/>"))
		} else if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_PREPROCESSING()) == 0))) {
			return jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), OrderHistoryHelper__uget_id(this)), jr_literal(&jls_4c73c5743120, " has been cancelled.<br/>"))
		} else if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_PARTIALLYSHIPPED()) == 0))) {
			return jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), OrderHistoryHelper__uget_id(this)), jr_literal(&jls_f8bea53c8fca, " Partially Shipped. You can cancel unshipped items, but not the whole order.<br/>"))
		} else if jt(jb((jm_compareTo_1__hS(l_status, OrderHistoryData__sget_PROCESSING()) == 0))) {
			var l_orderHistoryEntityInterface int64 = OrderHistoryEntityFactory__s_getInstance_0()
			_ = l_orderHistoryEntityInterface
			if (jexc != 0) {
				break
			}
			jm_setStatus_2__hSS(l_orderHistoryEntityInterface, OrderHistoryHelper__uget_id(this), OrderHistoryHelper__uget_newStatus(this))
			if (jexc != 0) {
				break
			}
			return jr_concat(jr_concat(jr_literal(&jls_d8b941f1d632, "Order "), OrderHistoryHelper__uget_id(this)), jr_literal(&jls_4c73c5743120, " has been cancelled.<br/>"))
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_e45705448e83, "setOrderStatus()"))
			if (jexc != 0) {
				break
			}
		}
		return jr_literal(&jls_d1793ee0bff4, "Error Setting Order Status")
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_74177c2d9bd3, "Failed to set order status")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_e45705448e83, "setOrderStatus()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_679476d5723c, "<br/>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_679476d5723c, "<br/>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0dc0e24062f1 int64 = 0
var jls_d8b941f1d632 int64 = 0
var jls_cf161e988436 int64 = 0
var jls_26c669d1a945 int64 = 0
var jls_4c73c5743120 int64 = 0
var jls_f8bea53c8fca int64 = 0
var jls_e45705448e83 int64 = 0
var jls_d1793ee0bff4 int64 = 0
var jls_74177c2d9bd3 int64 = 0
var jls_679476d5723c int64 = 0
var jls_65078d1a9ec5 int64 = 0

