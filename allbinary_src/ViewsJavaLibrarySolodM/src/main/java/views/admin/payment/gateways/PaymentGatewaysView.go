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
// jpackage views.admin.payment.gateways
// jclass PaymentGatewaysView extends HttpStoreComponentView implements DomNodeInterface
// jfield PaymentGatewaysView logUtil paymentGatewayVector
var PaymentGatewaysView__sinit int64 = 0
func PaymentGatewaysView__clinit() int64 {
	if (PaymentGatewaysView__sinit != 0) {
		return 0
	}
	PaymentGatewaysView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func PaymentGatewaysView__initFields(this int64) int64 {
	PaymentGatewaysView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewaysView__init_2(this int64, p_transformInfoInterface int64, p_gatewayVector int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_gatewayVector int64 = p_gatewayVector
	_ = l_gatewayVector
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewaysView__initFields(this)
	PaymentGatewaysView__uset_paymentGatewayVector(this, l_gatewayVector)
	return 0
	return 0
}
func PaymentGatewaysView__new_2(p_transformInfoInterface int64, p_gatewayVector int64) int64 {
	PaymentGatewaysView__clinit()
	var this int64 = jnew(jcid_PaymentGatewaysView, jsize_PaymentGatewaysView)
	_ = this
	PaymentGatewaysView__init_2(this, p_transformInfoInterface, p_gatewayVector)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewaysView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_storeName int64 = jm_getStoreName_0(jm_getTransformInfoInterface_0(this))
		_ = l_storeName
		if (jexc != 0) {
			break
		}
		var l_paymentGatewaysNode int64 = jm_createElement_1__hU(l_document, PaymentGatewaysData__sget_NAME())
		_ = l_paymentGatewaysNode
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(PaymentGatewaysView__uget_paymentGatewayVector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71319 bool = true
			_ = jfirst_N71319
			for {
				if (!jfirst_N71319) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71319 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_paymentType int64 = jm_get_1__hI(PaymentGatewaysView__uget_paymentGatewayVector(this), l_index)
				_ = l_paymentType
				if (jexc != 0) {
					break
				}
				var l_hashMap int64 = jm_toHashMap_0(l_paymentType)
				_ = l_hashMap
				if (jexc != 0) {
					break
				}
				jm_put_2__hSS(l_hashMap, jgetf_DEFAULT(EntryData__s_getInstance_0()), jm_getName_0(jm_getBasicPaymentType_0(jm_getDefault_1__hS(PaymentTypeUtil__s_getInstance_0(), l_storeName))))
				if (jexc != 0) {
					break
				}
				var l_paymentGatewayNode int64 = ModDomHelper__s_createNodeWithValueNodes_3__hOSO(l_document, jm_toString_0(PaymentGatewayData__sget_NAME()), l_hashMap)
				_ = l_paymentGatewayNode
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hO(l_paymentGatewaysNode, l_paymentGatewayNode)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_paymentGatewaysNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewaysView__uget_logUtil(this), jgetf_FAILURE(PaymentGatewaysView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func PaymentGatewaysView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewaysView__m_view_0(this int64) int64 {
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
		var l_error int64 = jr_literal(&jls_131fe01069ea, "Failed to view payment gateways")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewaysView__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewaysView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_8cdc0846775d int64 = 0
var jls_131fe01069ea int64 = 0
var jls_31561f353a43 int64 = 0

