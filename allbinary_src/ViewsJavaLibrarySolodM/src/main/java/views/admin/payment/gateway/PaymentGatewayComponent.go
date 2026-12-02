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
// jpackage views.admin.payment.gateway
// jclass PaymentGatewayComponent extends HttpStoreComponentView
// jfield PaymentGatewayComponent logUtil paymentGatewayInterface
var PaymentGatewayComponent__sinit int64 = 0
func PaymentGatewayComponent__clinit() int64 {
	if (PaymentGatewayComponent__sinit != 0) {
		return 0
	}
	PaymentGatewayComponent__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func PaymentGatewayComponent__initFields(this int64) int64 {
	PaymentGatewayComponent__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayComponent__init_2(this int64, p_transformInfoInterface int64, p_paymentGatewayInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_paymentGatewayInterface int64 = p_paymentGatewayInterface
	_ = l_paymentGatewayInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayComponent__initFields(this)
	PaymentGatewayComponent__uset_paymentGatewayInterface(this, l_paymentGatewayInterface)
	return 0
	return 0
}
func PaymentGatewayComponent__new_2(p_transformInfoInterface int64, p_paymentGatewayInterface int64) int64 {
	PaymentGatewayComponent__clinit()
	var this int64 = jnew(jcid_PaymentGatewayComponent, jsize_PaymentGatewayComponent)
	_ = this
	PaymentGatewayComponent__init_2(this, p_transformInfoInterface, p_paymentGatewayInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayComponent__m_addDomNodeInterfaces_0(this int64) int64 {
	var l_paymentType int64 = jm_get_1__hS(BasicPaymentTypeUtil__s_getInstance_0(), jm_getName_0(PaymentGatewayComponent__uget_paymentGatewayInterface(this)))
	_ = l_paymentType
	if (jexc != 0) {
		return 0
	}
	var l_paymentGatewayDomNodeFactoryInterface int64 = jm_getPaymentGatewayDomNodeFactoryInterface_0(l_paymentType)
	_ = l_paymentGatewayDomNodeFactoryInterface
	if (jexc != 0) {
		return 0
	}
	var l_domNodeInterface int64 = jm_getInstance_1__hO(l_paymentGatewayDomNodeFactoryInterface, PaymentGatewayComponent__uget_paymentGatewayInterface(this))
	_ = l_domNodeInterface
	if (jexc != 0) {
		return 0
	}
	jm_addDomNodeInterface_1__hO(this, l_domNodeInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayComponent__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_f0e161b19f36, "Failed to view payment gateway")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayComponent__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayComponent__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_f0e161b19f36 int64 = 0
var jls_31561f353a43 int64 = 0

