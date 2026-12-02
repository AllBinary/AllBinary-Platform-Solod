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
// jpackage tags.generic.order.history
// jclass OrderHistoryTag extends StoreValidationTransformTag
// jfield OrderHistoryTag logUtil status
var OrderHistoryTag__sinit int64 = 0
func OrderHistoryTag__clinit() int64 {
	if (OrderHistoryTag__sinit != 0) {
		return 0
	}
	OrderHistoryTag__sinit = 1
	StoreValidationTransformTag__clinit()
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
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryTag__initFields(this)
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
		var l_anyType int64 = jm_getInstance_2__hUU(OrderHistoryHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), OrderHistoryTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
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
		var l_error int64 = jr_literal(&jls_767a31ca1a9c, "Failed to view order table")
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
		jm_setName_1__hS(this, jr_literal(&jls_cb6d9982d893, "Basic Order History View"))
		if (jexc != 0) {
			break
		}
		jm_setObjectFile_1__hS(this, jr_literal(&jls_b61232c07854, "views.generic.order.history.ValidationView"))
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), OrderHistoryData__sget_SETSTATUS()) == 0))) {
				jm_put_2__hSS(jm_getPropertiesHashMap_0(this), OrderHistoryData__sget_STATUS(), OrderHistoryTag__uget_status(this))
				if (jexc != 0) {
					break
				}
				jm_print_1(jm_getOut_0(OrderHistoryTag__uget_pageContext(this)), jr_strOf(jm_setOrderStatus_0(this)))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hU(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			}
			return StoreValidationTransformTag__m_doStartTag_0(this)
		}
		jthrow(Exception__new_1(jr_literal(&jls_c86cc543c8f7, "Command Null")))
		if (jexc != 0) {
			break
		}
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
var jls_767a31ca1a9c int64 = 0
var jls_e45705448e83 int64 = 0
var jls_cb6d9982d893 int64 = 0
var jls_b61232c07854 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

