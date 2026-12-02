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
// jclass OrderHistoryRequestHelper extends TagHelper
// jfield OrderHistoryRequestHelper logUtil abeClientInformation request id groupId status
var OrderHistoryRequestHelper__sinit int64 = 0
func OrderHistoryRequestHelper__clinit() int64 {
	if (OrderHistoryRequestHelper__sinit != 0) {
		return 0
	}
	OrderHistoryRequestHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func OrderHistoryRequestHelper__initFields(this int64) int64 {
	OrderHistoryRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	OrderHistoryRequestHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryRequestHelper__initFields(this)
	OrderHistoryRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	OrderHistoryRequestHelper__clinit()
	var this int64 = jnew(jcid_OrderHistoryRequestHelper, jsize_OrderHistoryRequestHelper)
	_ = this
	OrderHistoryRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryRequestHelper__m_getFormData_0(this int64) int64 {
	OrderHistoryRequestHelper__uset_id(this, jm_getParameter_1__hS(OrderHistoryRequestHelper__uget_request(this), OrderData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryRequestHelper__uset_groupId(this, jm_getParameter_1__hS(OrderHistoryRequestHelper__uget_request(this), ShippingMethodData__sget_GROUP()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryRequestHelper__uset_status(this, jm_getParameter_1__hS(OrderHistoryRequestHelper__uget_request(this), OrderHistoryData__sget_STATUS()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryRequestHelper__m_setOrderStatus_0(this int64) int64 {
	for {
		if jt(jb((jm_compareTo_1__hS(OrderHistoryRequestHelper__uget_groupId(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0())) != 0))) {
			if jt(jm_isEverythingShipped_1__hS(OrderItemsEntityFactory__s_getInstance_0(), OrderHistoryRequestHelper__uget_id(this))) {
				OrderHistoryRequestHelper__uset_status(this, OrderHistoryData__sget_SHIPPED())
			} else {
				OrderHistoryRequestHelper__uset_status(this, OrderHistoryData__sget_PARTIALLYSHIPPED())
			}
		}
		var l_success int64 = jr_concat(jr_literal(&jls_0dc0e24062f1, "Status successfully set to: "), OrderHistoryRequestHelper__uget_status(this))
		_ = l_success
		jm_setStatus_2__hSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryRequestHelper__uget_id(this), OrderHistoryRequestHelper__uget_status(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryRequestHelper__uget_logUtil(this), jr_literal(&jls_02cdc0a219fb, "Success"), this, jr_literal(&jls_e45705448e83, "setOrderStatus()"))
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
		var l_error int64 = jr_literal(&jls_74177c2d9bd3, "Failed to set order status")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_e45705448e83, "setOrderStatus()"), l_e)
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
func OrderHistoryRequestHelper__m_setOrderStatus_1__pS(this int64, p_newStatus int64) int64 {
	var l_newStatus int64 = p_newStatus
	_ = l_newStatus
	for {
		if jt(jb((l_newStatus == 0))) {
			l_newStatus = OrderHistoryRequestHelper__uget_status(this)
		}
		var l_success int64 = jr_concat(jr_literal(&jls_0dc0e24062f1, "Status successfully set to: "), l_newStatus)
		_ = l_success
		jm_setStatus_2__hSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryRequestHelper__uget_id(this), l_newStatus)
		if (jexc != 0) {
			break
		}
		var l_orderHistory int64 = jm_getOrder_1__hS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryRequestHelper__uget_id(this))
		_ = l_orderHistory
		if (jexc != 0) {
			break
		}
		jm_process_0(OrderStatusEmail__new_2(OrderHistoryRequestHelper__uget_abeClientInformation(this), l_orderHistory))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryRequestHelper__uget_logUtil(this), jr_literal(&jls_02cdc0a219fb, "Success"), this, jr_literal(&jls_e45705448e83, "setOrderStatus()"))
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
		var l_error int64 = jr_literal(&jls_767a31ca1a9c, "Failed to view order table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_cad5d7ed5c6c, "setOrderStatus(newStatus)"), l_e)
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
var jls_0dc0e24062f1 int64 = 0
var jls_02cdc0a219fb int64 = 0
var jls_e45705448e83 int64 = 0
var jls_74177c2d9bd3 int64 = 0
var jls_767a31ca1a9c int64 = 0
var jls_cad5d7ed5c6c int64 = 0

