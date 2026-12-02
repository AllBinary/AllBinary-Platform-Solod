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
// jclass PaymentGatewaysData extends Object
var PaymentGatewaysData__sinit int64 = 0
var PaymentGatewaysData__sv_NAME int64 = 0
func PaymentGatewaysData__sget_NAME() int64 {
	PaymentGatewaysData__clinit()
	return PaymentGatewaysData__sv_NAME
	return 0
}
func PaymentGatewaysData__sset_NAME(v int64) int64 {
	PaymentGatewaysData__clinit()
	PaymentGatewaysData__sv_NAME = v
	return v
	return 0
}
func PaymentGatewaysData__clinit() int64 {
	if (PaymentGatewaysData__sinit != 0) {
		return 0
	}
	PaymentGatewaysData__sinit = 1
	Object__clinit()
	PaymentGatewaysData__sv_NAME = jr_literal(&jls_170b4a3fe57c, "PAYMENTGATEWAYS_NAME")
	return 0
	return 0
}
func PaymentGatewaysData__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewaysData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewaysData__initFields(this)
	return 0
	return 0
}
func PaymentGatewaysData__new_0() int64 {
	PaymentGatewaysData__clinit()
	var this int64 = jnew(jcid_PaymentGatewaysData, jsize_PaymentGatewaysData)
	_ = this
	PaymentGatewaysData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_170b4a3fe57c int64 = 0

