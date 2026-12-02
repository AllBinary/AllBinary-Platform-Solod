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
// jclass PaymentGatewayViewAbstract extends TransformInfoHttpComposite
// jfield PaymentGatewayViewAbstract paymentGatewayPrimaryKey
var PaymentGatewayViewAbstract__sinit int64 = 0
func PaymentGatewayViewAbstract__clinit() int64 {
	if (PaymentGatewayViewAbstract__sinit != 0) {
		return 0
	}
	PaymentGatewayViewAbstract__sinit = 1
	TransformInfoHttpComposite__clinit()
	return 0
	return 0
}
func PaymentGatewayViewAbstract__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewayViewAbstract__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	TransformInfoHttpComposite__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayViewAbstract__initFields(this)
	jm_getFormData_1__hO(this, jm_getRequest_0(jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayViewAbstract__new_1(p_transformInfoInterface int64) int64 {
	PaymentGatewayViewAbstract__clinit()
	var this int64 = jnew(jcid_PaymentGatewayViewAbstract, jsize_PaymentGatewayViewAbstract)
	_ = this
	PaymentGatewayViewAbstract__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayViewAbstract__m_getFormData_1__pO(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_storeName int64 = jm_getStoreName_0(jm_getWeblisketSession_0(this))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	var l_gatewayName int64 = jm_getParameter_1__hS(l_request, jm_toString_0(PaymentGatewayData__sget_NAME()))
	_ = l_gatewayName
	if (jexc != 0) {
		return 0
	}
	jm_setPaymentGatewayPrimaryKey_1__hO(this, PaymentGatewayPrimaryKey__new_2(l_storeName, l_gatewayName))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayViewAbstract__m_getPaymentGatewayPrimaryKey_0(this int64) int64 {
	return PaymentGatewayViewAbstract__uget_paymentGatewayPrimaryKey(this)
	return 0
	return 0
}
func PaymentGatewayViewAbstract__m_setPaymentGatewayPrimaryKey_1__pO(this int64, p_paymentGatewayPrimaryKey int64) int64 {
	var l_paymentGatewayPrimaryKey int64 = p_paymentGatewayPrimaryKey
	_ = l_paymentGatewayPrimaryKey
	PaymentGatewayViewAbstract__uset_paymentGatewayPrimaryKey(this, l_paymentGatewayPrimaryKey)
	return 0
	return 0
}

