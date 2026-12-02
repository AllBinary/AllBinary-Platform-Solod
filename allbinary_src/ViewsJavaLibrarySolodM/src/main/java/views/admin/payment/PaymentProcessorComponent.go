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
// jpackage views.admin.payment
// jclass PaymentProcessorComponent extends HttpStoreComponentView
// jfield PaymentProcessorComponent logUtil
var PaymentProcessorComponent__sinit int64 = 0
func PaymentProcessorComponent__clinit() int64 {
	if (PaymentProcessorComponent__sinit != 0) {
		return 0
	}
	PaymentProcessorComponent__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func PaymentProcessorComponent__initFields(this int64) int64 {
	PaymentProcessorComponent__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentProcessorComponent__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PaymentProcessorComponent__initFields(this)
	return 0
	return 0
}
func PaymentProcessorComponent__new_1(p_transformInfoInterface int64) int64 {
	PaymentProcessorComponent__clinit()
	var this int64 = jnew(jcid_PaymentProcessorComponent, jsize_PaymentProcessorComponent)
	_ = this
	PaymentProcessorComponent__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentProcessorComponent__m_addDomNodeInterfaces_0(this int64) int64 {
	var l_paymentProcessorInterface int64 = jm_getInstance_1__hU(PaymentProcessorInterfaceFactory__s_getInstance_0(), jm_getTransformInfoInterface_0(this))
	_ = l_paymentProcessorInterface
	if (jexc != 0) {
		return 0
	}
	jm_process_0(l_paymentProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
	_ = l_httpTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	jm_removeBasket_0(jm_getWeblisketSession_0(l_httpTransformInfoInterface))
	if (jexc != 0) {
		return 0
	}
	jm_addDomNodeInterface_1__hO(this, l_paymentProcessorInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentProcessorComponent__m_view_0(this int64) int64 {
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentProcessorComponent__uget_logUtil(this), jgetf_EXCEPTION(PaymentProcessorComponent__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_31561f353a43 int64 = 0

