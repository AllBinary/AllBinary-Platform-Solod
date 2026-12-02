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
// jclass PaymentGatewayInterfaceFactory extends Object implements PaymentGatewayInterfaceFactoryInterface
// jfield PaymentGatewayInterfaceFactory logUtil
var PaymentGatewayInterfaceFactory__sinit int64 = 0
func PaymentGatewayInterfaceFactory__clinit() int64 {
	if (PaymentGatewayInterfaceFactory__sinit != 0) {
		return 0
	}
	PaymentGatewayInterfaceFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentGatewayInterfaceFactory__initFields(this int64) int64 {
	PaymentGatewayInterfaceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayInterfaceFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayInterfaceFactory__initFields(this)
	return 0
	return 0
}
func PaymentGatewayInterfaceFactory__new_0() int64 {
	PaymentGatewayInterfaceFactory__clinit()
	var this int64 = jnew(jcid_PaymentGatewayInterfaceFactory, jsize_PaymentGatewayInterfaceFactory)
	_ = this
	PaymentGatewayInterfaceFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayInterfaceFactory__m_getInstance_1__pO(this int64, p_httpServletRequest int64) int64 {
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayInterfaceFactory__uget_logUtil(this), jr_literal(&jls_ca9788fb2cea, "Getting"), this, jgetf_GET_INSTANCE(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		return jm_getInstance_1__hU(this, jm_toHashMap_0(RequestParams__new_1(l_httpServletRequest)))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayInterfaceFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_5d693d6dc13a, "getInstance(HttpServletRequest)"), l_e)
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
func PaymentGatewayInterfaceFactory__m_getInstance_1__pO(this int64, p_paymentType int64) int64 {
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_NAME()), jm_getName_0(l_paymentType))
	if (jexc != 0) {
		return 0
	}
	return jm_getInstance_1__hO(this, l_hashMap)
	return 0
	return 0
}
func PaymentGatewayInterfaceFactory__m_getInstance_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_gatewayName int64 = jm_get_1__hS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_NAME()))
		_ = l_gatewayName
		if (jexc != 0) {
			break
		}
		var l_paymentType int64 = jm_get_1__hS(BasicPaymentTypeUtil__s_getInstance_0(), l_gatewayName)
		_ = l_paymentType
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENT(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayInterfaceFactory__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_66c6931561a0, "Getting PaymentGatewayInterface for PaymentType: "), jm_getName_0(l_paymentType)), jr_literal(&jls_0bb3e1b15cdd, " with: ")), jr_strOf(l_hashMap)), this, jgetf_GET_INSTANCE(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		var l_paymentGatewayInterfaceFactoryInterface int64 = jm_getPaymentGatewayInterfaceFactoryInterface_0(l_paymentType)
		_ = l_paymentGatewayInterfaceFactoryInterface
		if (jexc != 0) {
			break
		}
		return jm_getInstance_1__hO(l_paymentGatewayInterfaceFactoryInterface, l_hashMap)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PAYMENTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayInterfaceFactory__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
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
var jls_ca9788fb2cea int64 = 0
var jls_5d693d6dc13a int64 = 0
var jls_66c6931561a0 int64 = 0
var jls_0bb3e1b15cdd int64 = 0

