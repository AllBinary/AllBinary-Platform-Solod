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
// jclass PaymentGatewayView extends Object implements DomNodeInterface
// jfield PaymentGatewayView logUtil commonStrings paymentGatewayInterface
var PaymentGatewayView__sinit int64 = 0
func PaymentGatewayView__clinit() int64 {
	if (PaymentGatewayView__sinit != 0) {
		return 0
	}
	PaymentGatewayView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func PaymentGatewayView__initFields(this int64) int64 {
	PaymentGatewayView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayView__init_1(this int64, p_paymentGatewayInterface int64) int64 {
	var l_paymentGatewayInterface int64 = p_paymentGatewayInterface
	_ = l_paymentGatewayInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayView__initFields(this)
	PaymentGatewayView__uset_paymentGatewayInterface(this, l_paymentGatewayInterface)
	return 0
	return 0
}
func PaymentGatewayView__new_1(p_paymentGatewayInterface int64) int64 {
	PaymentGatewayView__clinit()
	var this int64 = jnew(jcid_PaymentGatewayView, jsize_PaymentGatewayView)
	_ = this
	PaymentGatewayView__init_1(this, p_paymentGatewayInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayView__m_getPaymentGatewayInterface_0(this int64) int64 {
	return PaymentGatewayView__uget_paymentGatewayInterface(this)
	return 0
	return 0
}
func PaymentGatewayView__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func PaymentGatewayView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PaymentGatewayView__uget_logUtil(this), jgetf_START(PaymentGatewayView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
			if (jexc != 0) {
				break
			}
		}
		var l_hashMap int64 = jm_toHashMap_0(PaymentGatewayMapping__new_1(PaymentGatewayView__uget_paymentGatewayInterface(this)))
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		jm_putAll_1__hO(l_hashMap, jm_toHashMap_0(this))
		if (jexc != 0) {
			break
		}
		var l_paymentGatewayNode int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, jm_toString_0(PaymentGatewayData__sget_NAME()), l_hashMap)
		_ = l_paymentGatewayNode
		if (jexc != 0) {
			break
		}
		return l_paymentGatewayNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayView__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
var jls_8cdc0846775d int64 = 0

