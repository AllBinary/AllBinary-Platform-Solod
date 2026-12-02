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
// jpackage views.admin.payment.gateways
// jclass SelectExistingView extends PaymentGatewayViewAbstract
// jfield SelectExistingView logUtil
var SelectExistingView__sinit int64 = 0
func SelectExistingView__clinit() int64 {
	if (SelectExistingView__sinit != 0) {
		return 0
	}
	SelectExistingView__sinit = 1
	PaymentGatewayViewAbstract__clinit()
	return 0
	return 0
}
func SelectExistingView__initFields(this int64) int64 {
	SelectExistingView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SelectExistingView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	PaymentGatewayViewAbstract__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	SelectExistingView__initFields(this)
	return 0
	return 0
}
func SelectExistingView__new_1(p_transformInfoInterface int64) int64 {
	SelectExistingView__clinit()
	var this int64 = jnew(jcid_SelectExistingView, jsize_SelectExistingView)
	_ = this
	SelectExistingView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SelectExistingView__m_view_0(this int64) int64 {
	for {
		var l_paymentGatewayEntityInterface int64 = PaymentGatewayEntityFactory__s_getInstance_0()
		_ = l_paymentGatewayEntityInterface
		if (jexc != 0) {
			break
		}
		var l_existingGateways int64 = jm_findPaymentTypeVectorByStore_1__hS(l_paymentGatewayEntityInterface, jm_getStoreName_0(jm_getPaymentGatewayPrimaryKey_0(this)))
		_ = l_existingGateways
		if (jexc != 0) {
			break
		}
		return jm_view_0(PaymentGatewaysView__new_2(jm_getTransformInfoInterface_0(this), l_existingGateways))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(SelectExistingView__uget_logUtil(this), jgetf_EXCEPTION(SelectExistingView__uget_commonStrings(this)), this, jr_literal(&jls_083325d7625d, "view"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_083325d7625d int64 = 0

