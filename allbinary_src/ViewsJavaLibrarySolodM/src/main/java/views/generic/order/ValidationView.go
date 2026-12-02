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
// jpackage views.generic.order
// jclass ValidationView extends OrderView implements ValidationComponentInterface
// jfield ValidationView logUtil
var ValidationView__sinit int64 = 0
func ValidationView__clinit() int64 {
	if (ValidationView__sinit != 0) {
		return 0
	}
	ValidationView__sinit = 1
	OrderView__clinit()
	return 0
	return 0
}
func ValidationView__initFields(this int64) int64 {
	ValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	OrderView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	ValidationView__initFields(this)
	return 0
	return 0
}
func ValidationView__new_1(p_transformInfoInterface int64) int64 {
	ValidationView__clinit()
	var this int64 = jnew(jcid_ValidationView, jsize_ValidationView)
	_ = this
	ValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		if jt(jb((jm_isIdValid_0(ValidationView__uget_order(this)) == 0))) {
			return 0
		} else {
			ValidationView__uset_orderHistory(this, OrderHistoryFactory__s_getInstance_1__hS(jm_getId_0(ValidationView__uget_order(this))))
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((ValidationView__uget_orderHistory(this) == 0))) || jt(jb((jm_isValid_0(ValidationView__uget_orderHistory(this)) == 0)))))) {
				return 0
			}
			var l_orderItems int64 = OrderItemsEntity__new_0()
			_ = l_orderItems
			if (jexc != 0) {
				break
			}
			ValidationView__uset_basketReview(this, jm_getBasketReview_1__hS(l_orderItems, jm_getId_0(ValidationView__uget_order(this))))
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((ValidationView__uget_basketReview(this) == 0))) || jt(jb((jm_isValid_0(ValidationView__uget_basketReview(this)) == 0)))))) {
				return 0
			}
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationView__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(ValidationView__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isIdValid_0(ValidationView__uget_order(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jm_getIdValidationInfo_0(ValidationView__uget_order(this)))
			if (jexc != 0) {
				break
			}
		} else {
			ValidationView__uset_orderHistory(this, OrderHistoryFactory__s_getInstance_1__hS(jm_getId_0(ValidationView__uget_order(this))))
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((ValidationView__uget_orderHistory(this) == 0))) || jt(jb((jm_isValid_0(ValidationView__uget_orderHistory(this)) == 0)))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f62302ffbf3e, "Order History data error for: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getId_0(ValidationView__uget_order(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderItems int64 = OrderItemsEntity__new_0()
			_ = l_orderItems
			if (jexc != 0) {
				break
			}
			ValidationView__uset_basketReview(this, jm_getBasketReview_1__hS(l_orderItems, jm_getId_0(ValidationView__uget_order(this))))
			if (jexc != 0) {
				break
			}
			if jt(jb((ValidationView__uget_basketReview(this) == 0))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_120d16173b79, "Order Items data error - does not exist for: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getId_0(ValidationView__uget_order(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_isValid_0(ValidationView__uget_basketReview(this)) == 0))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_72a48a8245e4, "Order Items data error - not valid for: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getId_0(ValidationView__uget_order(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2cb5532ce722, "<br />"))
				if (jexc != 0) {
					break
				}
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func ValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return OrderView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_f62302ffbf3e int64 = 0
var jls_2cb5532ce722 int64 = 0
var jls_120d16173b79 int64 = 0
var jls_72a48a8245e4 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

