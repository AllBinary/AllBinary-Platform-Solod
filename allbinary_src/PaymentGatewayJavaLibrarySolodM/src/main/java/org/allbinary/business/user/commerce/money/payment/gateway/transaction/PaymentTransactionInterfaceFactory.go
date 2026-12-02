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
// jpackage org.allbinary.business.user.commerce.money.payment.gateway.transaction
// jclass PaymentTransactionInterfaceFactory extends Object
// jfield PaymentTransactionInterfaceFactory logUtil
var PaymentTransactionInterfaceFactory__sinit int64 = 0
var PaymentTransactionInterfaceFactory__sv_instance int64 = 0
func PaymentTransactionInterfaceFactory__sget_instance() int64 {
	PaymentTransactionInterfaceFactory__clinit()
	return PaymentTransactionInterfaceFactory__sv_instance
	return 0
}
func PaymentTransactionInterfaceFactory__sset_instance(v int64) int64 {
	PaymentTransactionInterfaceFactory__clinit()
	PaymentTransactionInterfaceFactory__sv_instance = v
	return v
	return 0
}
func PaymentTransactionInterfaceFactory__clinit() int64 {
	if (PaymentTransactionInterfaceFactory__sinit != 0) {
		return 0
	}
	PaymentTransactionInterfaceFactory__sinit = 1
	Object__clinit()
	PaymentTransactionInterfaceFactory__sv_instance = PaymentTransactionInterfaceFactory__new_0()
	return 0
	return 0
}
func PaymentTransactionInterfaceFactory__initFields(this int64) int64 {
	PaymentTransactionInterfaceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTransactionInterfaceFactory__s_getInstance_0() int64 {
	PaymentTransactionInterfaceFactory__clinit()
	return PaymentTransactionInterfaceFactory__sget_instance()
	return 0
	return 0
}
func PaymentTransactionInterfaceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionInterfaceFactory__initFields(this)
	return 0
	return 0
}
func PaymentTransactionInterfaceFactory__new_0() int64 {
	PaymentTransactionInterfaceFactory__clinit()
	var this int64 = jnew(jcid_PaymentTransactionInterfaceFactory, jsize_PaymentTransactionInterfaceFactory)
	_ = this
	PaymentTransactionInterfaceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTransactionInterfaceFactory__m_getInstance_1__pO(this int64, p_orderReview int64) int64 {
	var l_orderReview int64 = p_orderReview
	_ = l_orderReview
	for {
		var l_gatewayName int64 = jm_getPaymentMethod_0(l_orderReview)
		_ = l_gatewayName
		if (jexc != 0) {
			break
		}
		if jt(jb((l_gatewayName != 0))) {
			var l_paymentType int64 = jm_get_1__hS(PaymentTypeUtil__s_getInstance_0(), l_gatewayName)
			_ = l_paymentType
			if (jexc != 0) {
				break
			}
			var l_paymentTransactionInterfaceFactoryInterface int64 = jm_getPaymentTransactionInterfaceFactoryInterface_0(l_paymentType)
			_ = l_paymentTransactionInterfaceFactoryInterface
			if (jexc != 0) {
				break
			}
			var l_paymentTransactionInterface int64 = jm_getInstance_1__hO(l_paymentTransactionInterfaceFactoryInterface, l_orderReview)
			_ = l_paymentTransactionInterface
			if (jexc != 0) {
				break
			}
			return l_paymentTransactionInterface
		}
		jthrow(Exception__new_1(jr_concat(jr_concat(jr_literal(&jls_b57ccae0a610, "Failed to create PaymentTransactionInterface: "), jr_literal(&jls_d949453ef8e7, "GatewayName is: ")), l_gatewayName)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(PaymentTransactionInterfaceFactory__uget_logUtil(this), jr_literal(&jls_ea5161bca90f, "Failed to generate test data"), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_b57ccae0a610 int64 = 0
var jls_d949453ef8e7 int64 = 0
var jls_ea5161bca90f int64 = 0

