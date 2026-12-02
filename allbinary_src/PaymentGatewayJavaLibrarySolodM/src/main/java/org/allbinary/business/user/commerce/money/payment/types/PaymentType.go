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
// jpackage org.allbinary.business.user.commerce.money.payment.types
// jclass PaymentType extends Object
// jfield PaymentType basicPaymentType paymentTransactionInterfaceFactoryInterface paymentProcessorInterfaceFactoryInterface
var PaymentType__sinit int64 = 0
func PaymentType__clinit() int64 {
	if (PaymentType__sinit != 0) {
		return 0
	}
	PaymentType__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentType__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentType__init_1(this int64, p_basicPaymentType int64) int64 {
	var l_basicPaymentType int64 = p_basicPaymentType
	_ = l_basicPaymentType
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentType__initFields(this)
	PaymentType__uset_basicPaymentType(this, l_basicPaymentType)
	PaymentType__uset_paymentTransactionInterfaceFactoryInterface(this, 0)
	PaymentType__uset_paymentProcessorInterfaceFactoryInterface(this, 0)
	jm_add_1__hO(PaymentTypeUtil__s_getInstance_0(), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentType__new_1(p_basicPaymentType int64) int64 {
	PaymentType__clinit()
	var this int64 = jnew(jcid_PaymentType, jsize_PaymentType)
	_ = this
	PaymentType__init_1(this, p_basicPaymentType)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentType__init_3(this int64, p_basicPaymentType int64, p_paymentTransactionInterfaceFactoryInterface int64, p_paymentProcessorInterfaceFactoryInterface int64) int64 {
	var l_basicPaymentType int64 = p_basicPaymentType
	_ = l_basicPaymentType
	var l_paymentTransactionInterfaceFactoryInterface int64 = p_paymentTransactionInterfaceFactoryInterface
	_ = l_paymentTransactionInterfaceFactoryInterface
	var l_paymentProcessorInterfaceFactoryInterface int64 = p_paymentProcessorInterfaceFactoryInterface
	_ = l_paymentProcessorInterfaceFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentType__initFields(this)
	PaymentType__uset_basicPaymentType(this, l_basicPaymentType)
	PaymentType__uset_paymentTransactionInterfaceFactoryInterface(this, l_paymentTransactionInterfaceFactoryInterface)
	PaymentType__uset_paymentProcessorInterfaceFactoryInterface(this, l_paymentProcessorInterfaceFactoryInterface)
	jm_add_1__hO(PaymentTypeUtil__s_getInstance_0(), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentType__new_3(p_basicPaymentType int64, p_paymentTransactionInterfaceFactoryInterface int64, p_paymentProcessorInterfaceFactoryInterface int64) int64 {
	PaymentType__clinit()
	var this int64 = jnew(jcid_PaymentType, jsize_PaymentType)
	_ = this
	PaymentType__init_3(this, p_basicPaymentType, p_paymentTransactionInterfaceFactoryInterface, p_paymentProcessorInterfaceFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentType__m_getPaymentTransactionInterfaceFactoryInterface_0(this int64) int64 {
	if jt(jb((PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this) == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_6f60c4e121f3, "PaymentTransactionInterfaceFactoryInterface is Null")))
		if (jexc != 0) {
			return 0
		}
	}
	return PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this)
	return 0
	return 0
}
func PaymentType__m_getPaymentProcessorInterfaceFactoryInterface_0(this int64) int64 {
	if jt(jb((PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this) == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_f6f2d083ad89, "PaymentProcessorInterfaceFactoryInterface is Null")))
		if (jexc != 0) {
			return 0
		}
	}
	return PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this)
	return 0
	return 0
}
func PaymentType__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_addAllList_1__hU(l_vector, jm_toVector_0(jm_getBasicPaymentType_0(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this) != 0))) {
		jm_add_1__hS(l_vector, jr_classNameOf(PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this)))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this) != 0))) {
		jm_add_1__hS(l_vector, jr_classNameOf(PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return l_vector
	return 0
	return 0
}
func PaymentType__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_putAll_1__hU(l_hashMap, jm_toHashMap_0(jm_getBasicPaymentType_0(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this) != 0))) {
		jm_put_2__hSS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_PAYMENTTRANSACTIONINTERFACEFACTORYINTERFACE()), jr_classNameOf(PaymentType__uget_paymentTransactionInterfaceFactoryInterface(this)))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this) != 0))) {
		jm_put_2__hSS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_PAYMENTPROCESSORINTERFACEFACTORYINTERFACE()), jr_classNameOf(PaymentType__uget_paymentProcessorInterfaceFactoryInterface(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return l_hashMap
	return 0
	return 0
}
func PaymentType__m_getBasicPaymentType_0(this int64) int64 {
	return PaymentType__uget_basicPaymentType(this)
	return 0
	return 0
}
var jls_6f60c4e121f3 int64 = 0
var jls_f6f2d083ad89 int64 = 0

