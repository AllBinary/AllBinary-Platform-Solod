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
// jpackage admin.tags
// jclass OrderHistoryTag extends TableTag
// jfield OrderHistoryTag logUtil status
var OrderHistoryTag__sinit int64 = 0
func OrderHistoryTag__clinit() int64 {
	if (OrderHistoryTag__sinit != 0) {
		return 0
	}
	OrderHistoryTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func OrderHistoryTag__initFields(this int64) int64 {
	OrderHistoryTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, OrderHistoryHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, OrderHistoryRequestHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryTag__new_0() int64 {
	OrderHistoryTag__clinit()
	var this int64 = jnew(jcid_OrderHistoryTag, jsize_OrderHistoryTag)
	_ = this
	OrderHistoryTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryTag__m_setStatus_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	OrderHistoryTag__uset_status(this, l_value)
	return 0
	return 0
}
func OrderHistoryTag__m_setOrderStatus_0(this int64) int64 {
	for {
		var l_request int64 = jm_getRequest_0(OrderHistoryTag__uget_pageContext(this))
		_ = l_request
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_getInstance_2__hUU(OrderHistoryRequestHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), OrderHistoryTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jb((OrderHistoryTag__uget_status(this) == 0))) {
			var l_helperClass int64 = jr_classNameOf(l_anyType)
			_ = l_helperClass
			if (jexc != 0) {
				break
			}
			var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_17156e126913, "setOrderStatus"), 0)
			_ = l_method
			if (jexc != 0) {
				break
			}
			var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
			_ = l_result
			if (jexc != 0) {
				break
			}
			return l_result
		} else {
			var l_helperClass int64 = jr_classNameOf(l_anyType)
			_ = l_helperClass
			if (jexc != 0) {
				break
			}
			var l_methodParams int64 = jr_aput(jr_newArray(1), 0, jr_classNameOf(OrderHistoryTag__uget_status(this)))
			_ = l_methodParams
			if (jexc != 0) {
				break
			}
			var l_method int64 = jm_getMethod_2__hSA(l_helperClass, jr_literal(&jls_17156e126913, "setOrderStatus"), l_methodParams)
			_ = l_method
			if (jexc != 0) {
				break
			}
			var l_methodArgs int64 = jr_aput(jr_newArray(1), 0, OrderHistoryTag__uget_status(this))
			_ = l_methodArgs
			var l_result int64 = jm_invoke_2__hOA(l_method, l_anyType, l_methodArgs)
			_ = l_result
			if (jexc != 0) {
				break
			}
			return l_result
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_c8531ba0aade, "Failed to set Order Status")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryTag__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryTag__uget_commonStrings(this)), this, jr_literal(&jls_e45705448e83, "setOrderStatus()"), l_e)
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
func OrderHistoryTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jm_getCommand_0(this) != 0))) {
				jm_put_2__hSS(jm_getPropertiesHashMap_0(this), OrderHistoryData__sget_STATUS(), OrderHistoryTag__uget_status(this))
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), OrderHistoryData__sget_SETSTATUS()) == 0))) {
					jm_setOrderStatus_0(this)
					if (jexc != 0) {
						break
					}
				} else {
					return TableTag__m_doStartTag_0(this)
				}
			}
		}
		return OrderHistoryTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(OrderHistoryTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return OrderHistoryTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(OrderHistoryTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return OrderHistoryTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_17156e126913 int64 = 0
var jls_c8531ba0aade int64 = 0
var jls_e45705448e83 int64 = 0

