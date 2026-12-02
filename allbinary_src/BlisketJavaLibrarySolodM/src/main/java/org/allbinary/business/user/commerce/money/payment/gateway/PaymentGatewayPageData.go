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
// jpackage org.allbinary.business.user.commerce.money.payment.gateway
// jclass PaymentGatewayPageData extends Object
// jfield PaymentGatewayPageData MAKEPAYMENT CHECKOUT SHIPPING SHIPPINGADDRESS SHIPPINGADDRESSACTION BILLINGADDRESS PAYMENT AUTHORIZE FINISH
var PaymentGatewayPageData__sinit int64 = 0
var PaymentGatewayPageData__sv_EXTENSION int64 = 0
func PaymentGatewayPageData__sget_EXTENSION() int64 {
	PaymentGatewayPageData__clinit()
	return PaymentGatewayPageData__sv_EXTENSION
	return 0
}
func PaymentGatewayPageData__sset_EXTENSION(v int64) int64 {
	PaymentGatewayPageData__clinit()
	PaymentGatewayPageData__sv_EXTENSION = v
	return v
	return 0
}
var PaymentGatewayPageData__sv_NAME int64 = 0
func PaymentGatewayPageData__sget_NAME() int64 {
	PaymentGatewayPageData__clinit()
	return PaymentGatewayPageData__sv_NAME
	return 0
}
func PaymentGatewayPageData__sset_NAME(v int64) int64 {
	PaymentGatewayPageData__clinit()
	PaymentGatewayPageData__sv_NAME = v
	return v
	return 0
}
var PaymentGatewayPageData__sv_FORWARDMAKEPAYMENT int64 = 0
func PaymentGatewayPageData__sget_FORWARDMAKEPAYMENT() int64 {
	PaymentGatewayPageData__clinit()
	return PaymentGatewayPageData__sv_FORWARDMAKEPAYMENT
	return 0
}
func PaymentGatewayPageData__sset_FORWARDMAKEPAYMENT(v int64) int64 {
	PaymentGatewayPageData__clinit()
	PaymentGatewayPageData__sv_FORWARDMAKEPAYMENT = v
	return v
	return 0
}
var PaymentGatewayPageData__sv_PAYMENTOPTIONS int64 = 0
func PaymentGatewayPageData__sget_PAYMENTOPTIONS() int64 {
	PaymentGatewayPageData__clinit()
	return PaymentGatewayPageData__sv_PAYMENTOPTIONS
	return 0
}
func PaymentGatewayPageData__sset_PAYMENTOPTIONS(v int64) int64 {
	PaymentGatewayPageData__clinit()
	PaymentGatewayPageData__sv_PAYMENTOPTIONS = v
	return v
	return 0
}
var PaymentGatewayPageData__sv_STARTCHECKOUT int64 = 0
func PaymentGatewayPageData__sget_STARTCHECKOUT() int64 {
	PaymentGatewayPageData__clinit()
	return PaymentGatewayPageData__sv_STARTCHECKOUT
	return 0
}
func PaymentGatewayPageData__sset_STARTCHECKOUT(v int64) int64 {
	PaymentGatewayPageData__clinit()
	PaymentGatewayPageData__sv_STARTCHECKOUT = v
	return v
	return 0
}
func PaymentGatewayPageData__clinit() int64 {
	if (PaymentGatewayPageData__sinit != 0) {
		return 0
	}
	PaymentGatewayPageData__sinit = 1
	Object__clinit()
	PaymentGatewayPageData__sv_EXTENSION = jr_literal(&jls_60d36f59fb67, ".jsp")
	PaymentGatewayPageData__sv_NAME = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	PaymentGatewayPageData__sv_FORWARDMAKEPAYMENT = jr_literal(&jls_76407dbe188e, "MakePayment.jsp")
	PaymentGatewayPageData__sv_PAYMENTOPTIONS = jr_concat(jr_literal(&jls_b8abddc484cc, "PaymentOptions"), PaymentGatewayPageData__sget_EXTENSION())
	PaymentGatewayPageData__sv_STARTCHECKOUT = jr_concat(jr_literal(&jls_345029891431, "StartCheckout"), PaymentGatewayPageData__sget_EXTENSION())
	return 0
	return 0
}
func PaymentGatewayPageData__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewayPageData__init_2(this int64, p_location int64, p_paymentMethod int64) int64 {
	var l_location int64 = p_location
	_ = l_location
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__initFields(this)
	var l_paymentMethodString int64 = jr_concat(PaymentGatewayPageData__sget_NAME(), l_paymentMethod)
	_ = l_paymentMethodString
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_location)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dda22f0cd005, "MakePayment"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_MAKEPAYMENT(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dc78bb20349b, "Checkout"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_CHECKOUT(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_70ccc4e360ca, "Shipping"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_SHIPPING(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_34715c6e57fb, "ShippingAddress"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_SHIPPINGADDRESS(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4bcf3a5dfb07, "ShippingAddressAction"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_SHIPPINGADDRESSACTION(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8752ebf111f4, "BillingAddress"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_BILLINGADDRESS(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_02e0f2a9bd20, "Payment"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_PAYMENT(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d744de405a63, "Authorize"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_AUTHORIZE(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_paymentMethodString)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_aa929f4b7688, "PaymentFinish"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, PaymentGatewayPageData__sget_EXTENSION())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayPageData__uset_FINISH(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayPageData__new_2(p_location int64, p_paymentMethod int64) int64 {
	PaymentGatewayPageData__clinit()
	var this int64 = jnew(jcid_PaymentGatewayPageData, jsize_PaymentGatewayPageData)
	_ = this
	PaymentGatewayPageData__init_2(this, p_location, p_paymentMethod)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_60d36f59fb67 int64 = 0
var jls_76407dbe188e int64 = 0
var jls_b8abddc484cc int64 = 0
var jls_345029891431 int64 = 0
var jls_dda22f0cd005 int64 = 0
var jls_dc78bb20349b int64 = 0
var jls_70ccc4e360ca int64 = 0
var jls_34715c6e57fb int64 = 0
var jls_4bcf3a5dfb07 int64 = 0
var jls_8752ebf111f4 int64 = 0
var jls_02e0f2a9bd20 int64 = 0
var jls_d744de405a63 int64 = 0
var jls_aa929f4b7688 int64 = 0

