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
// jclass OrderItemsRequestHelper extends TagHelper
// jfield OrderItemsRequestHelper logUtil request id groupId status
var OrderItemsRequestHelper__sinit int64 = 0
func OrderItemsRequestHelper__clinit() int64 {
	if (OrderItemsRequestHelper__sinit != 0) {
		return 0
	}
	OrderItemsRequestHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func OrderItemsRequestHelper__initFields(this int64) int64 {
	OrderItemsRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderItemsRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderItemsRequestHelper__initFields(this)
	OrderItemsRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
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
func OrderItemsRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	OrderItemsRequestHelper__clinit()
	var this int64 = jnew(jcid_OrderItemsRequestHelper, jsize_OrderItemsRequestHelper)
	_ = this
	OrderItemsRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderItemsRequestHelper__m_getFormData_0(this int64) int64 {
	OrderItemsRequestHelper__uset_id(this, jm_getParameter_1__hS(OrderItemsRequestHelper__uget_request(this), OrderData__sget_ID()))
	if (jexc != 0) {
		return 0
	}
	OrderItemsRequestHelper__uset_groupId(this, jm_getParameter_1__hS(OrderItemsRequestHelper__uget_request(this), ShippingMethodData__sget_GROUP()))
	if (jexc != 0) {
		return 0
	}
	OrderItemsRequestHelper__uset_status(this, jm_getParameter_1__hS(OrderItemsRequestHelper__uget_request(this), OrderHistoryData__sget_STATUS()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderItemsRequestHelper__m_setOrderStatus_1__pS(this int64, p_newStatus int64) int64 {
	var l_newStatus int64 = p_newStatus
	_ = l_newStatus
	for {
		if jt(jb((l_newStatus == 0))) {
			l_newStatus = OrderItemsRequestHelper__uget_status(this)
		}
		var l_success int64 = jr_concat(jr_literal(&jls_0dc0e24062f1, "Status successfully set to: "), l_newStatus)
		_ = l_success
		jm_setStatus_3__hSSS(OrderItemsEntityFactory__s_getInstance_0(), OrderItemsRequestHelper__uget_id(this), OrderItemsRequestHelper__uget_groupId(this), l_newStatus)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderItemsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_cad5d7ed5c6c, "setOrderStatus(newStatus)"))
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
			jm_put_4__hSOSU(OrderItemsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderItemsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_cad5d7ed5c6c, "setOrderStatus(newStatus)"), l_e)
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
func OrderItemsRequestHelper__m_setOrderStatus_0(this int64) int64 {
	for {
		var l_success int64 = jr_concat(jr_literal(&jls_0dc0e24062f1, "Status successfully set to: "), OrderItemsRequestHelper__uget_status(this))
		_ = l_success
		jm_setStatus_3__hSSS(OrderItemsEntityFactory__s_getInstance_0(), OrderItemsRequestHelper__uget_id(this), OrderItemsRequestHelper__uget_groupId(this), OrderItemsRequestHelper__uget_status(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderItemsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_cad5d7ed5c6c, "setOrderStatus(newStatus)"))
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
			jm_put_4__hSOSU(OrderItemsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(OrderItemsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_cad5d7ed5c6c, "setOrderStatus(newStatus)"), l_e)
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
var jls_cad5d7ed5c6c int64 = 0
var jls_767a31ca1a9c int64 = 0

