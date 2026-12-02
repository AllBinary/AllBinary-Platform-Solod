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
// jclass PaymentGatewayEncryptedMapping extends Object implements TableMappingInterface
// jfield PaymentGatewayEncryptedMapping paymentGatewayInterface
var PaymentGatewayEncryptedMapping__sinit int64 = 0
func PaymentGatewayEncryptedMapping__clinit() int64 {
	if (PaymentGatewayEncryptedMapping__sinit != 0) {
		return 0
	}
	PaymentGatewayEncryptedMapping__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentGatewayEncryptedMapping__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewayEncryptedMapping__init_1(this int64, p_paymentGatewayInterface int64) int64 {
	var l_paymentGatewayInterface int64 = p_paymentGatewayInterface
	_ = l_paymentGatewayInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayEncryptedMapping__initFields(this)
	PaymentGatewayEncryptedMapping__uset_paymentGatewayInterface(this, l_paymentGatewayInterface)
	return 0
	return 0
}
func PaymentGatewayEncryptedMapping__new_1(p_paymentGatewayInterface int64) int64 {
	PaymentGatewayEncryptedMapping__clinit()
	var this int64 = jnew(jcid_PaymentGatewayEncryptedMapping, jsize_PaymentGatewayEncryptedMapping)
	_ = this
	PaymentGatewayEncryptedMapping__init_1(this, p_paymentGatewayInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayEncryptedMapping__m_toHashMap_0(this int64) int64 {
	return jm_toHashMap_1__hZ(PaymentGatewayEncryptedMapping__uget_paymentGatewayInterface(this), 1)
	return 0
	return 0
}
func PaymentGatewayEncryptedMapping__m_toVector_0(this int64) int64 {
	return jm_toVector_1__hZ(PaymentGatewayEncryptedMapping__uget_paymentGatewayInterface(this), 1)
	return 0
	return 0
}
func PaymentGatewayEncryptedMapping__m_getKey_0(this int64) int64 {
	return jm_getKey_0(PaymentGatewayEncryptedMapping__uget_paymentGatewayInterface(this))
	return 0
	return 0
}

