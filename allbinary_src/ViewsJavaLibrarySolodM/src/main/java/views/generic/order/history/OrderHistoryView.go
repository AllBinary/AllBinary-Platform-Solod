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
// jpackage views.generic.order.history
// jclass OrderHistoryView extends HttpStoreComponentView implements DomNodeInterface
// jfield OrderHistoryView logUtil request shipped partiallyShipped processing preprocessing cancelled
var OrderHistoryView__sinit int64 = 0
func OrderHistoryView__clinit() int64 {
	if (OrderHistoryView__sinit != 0) {
		return 0
	}
	OrderHistoryView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func OrderHistoryView__initFields(this int64) int64 {
	OrderHistoryView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__initFields(this)
	OrderHistoryView__uset_request(this, jm_getRequest_0(jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__uset_preprocessing(this, jm_getParameter_1__hS(OrderHistoryView__uget_request(this), OrderHistoryData__sget_PREPROCESSINGNAME()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__uset_shipped(this, jm_getParameter_1__hS(OrderHistoryView__uget_request(this), OrderHistoryData__sget_SHIPPEDNAME()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__uset_partiallyShipped(this, jm_getParameter_1__hS(OrderHistoryView__uget_request(this), OrderHistoryData__sget_PARTIALLYSHIPPEDNAME()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__uset_processing(this, jm_getParameter_1__hS(OrderHistoryView__uget_request(this), OrderHistoryData__sget_PROCESSINGNAME()))
	if (jexc != 0) {
		return 0
	}
	OrderHistoryView__uset_cancelled(this, jm_getParameter_1__hS(OrderHistoryView__uget_request(this), OrderHistoryData__sget_CANCELLEDNAME()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryView__new_1(p_transformInfoInterface int64) int64 {
	OrderHistoryView__clinit()
	var this int64 = jnew(jcid_OrderHistoryView, jsize_OrderHistoryView)
	_ = this
	OrderHistoryView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_node int64 = jm_createElement_1__hS(l_document, OrderData__sget_ORDERS())
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_orderHistoryEntity int64 = OrderHistoryEntity__new_0()
		_ = l_orderHistoryEntity
		if (jexc != 0) {
			break
		}
		var l_orderReviewVector int64 = jm_getOrders_1__hS(l_orderHistoryEntity, jm_getUserName_0(jm_getWeblisketSession_0(this)))
		_ = l_orderReviewVector
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_orderReviewVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76422 bool = true
			_ = jfirst_N76422
			for {
				if (!jfirst_N76422) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76422 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_orderHistory int64 = jm_get_1__hI(l_orderReviewVector, l_index)
				_ = l_orderHistory
				if (jexc != 0) {
					break
				}
				var l_orderHistoryNode int64 = jm_toXmlNode_1__hO(l_orderHistory, l_document)
				_ = l_orderHistoryNode
				if (jexc != 0) {
					break
				}
				var l_orderNode int64 = jm_createElement_1__hS(l_document, jm_getPaymentMethod_0(l_orderHistory))
				_ = l_orderNode
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OrderHistoryView__uget_logUtil(this), jr_literal(&jls_a5ab46862c63, "Attempt to View a users order history"), this, jr_literal(&jls_083325d7625d, "view"))
			if (jexc != 0) {
				break
			}
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PREPROCESSINGNAME(), OrderHistoryData__sget_PREPROCESSING()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PROCESSINGNAME(), OrderHistoryData__sget_PROCESSING()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_CANCELLEDNAME(), OrderHistoryData__sget_CANCELLED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PARTIALLYSHIPPEDNAME(), OrderHistoryData__sget_PARTIALLYSHIPPED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_SHIPPEDNAME(), OrderHistoryData__sget_SHIPPED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSU(l_document, GLOBALS2__sget_VIEWNAME(), GLOBALS2__sget_VIEW()))
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryView__uget_logUtil(this), jgetf_FAILURE(OrderHistoryView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func OrderHistoryView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OrderHistoryView__m_view_0(this int64) int64 {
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OrderHistoryView__uget_logUtil(this), jgetf_EXCEPTION(OrderHistoryView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_a5ab46862c63 int64 = 0
var jls_083325d7625d int64 = 0
var jls_8cdc0846775d int64 = 0
var jls_31561f353a43 int64 = 0

