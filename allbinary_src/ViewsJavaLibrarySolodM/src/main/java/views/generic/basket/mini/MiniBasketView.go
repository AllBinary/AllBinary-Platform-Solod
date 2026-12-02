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
// jpackage views.generic.basket.mini
// jclass MiniBasketView extends HttpStoreComponentView implements DomNodeInterface
// jfield MiniBasketView logUtil
var MiniBasketView__sinit int64 = 0
func MiniBasketView__clinit() int64 {
	if (MiniBasketView__sinit != 0) {
		return 0
	}
	MiniBasketView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func MiniBasketView__initFields(this int64) int64 {
	MiniBasketView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MiniBasketView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	MiniBasketView__initFields(this)
	return 0
	return 0
}
func MiniBasketView__new_1(p_transformInfoInterface int64) int64 {
	MiniBasketView__clinit()
	var this int64 = jnew(jcid_MiniBasketView, jsize_MiniBasketView)
	_ = this
	MiniBasketView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MiniBasketView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_basketInterface int64 = jm_getBasket_0(jm_getOrder_0(jm_getWeblisketSession_0(this)))
		_ = l_basketInterface
		if (jexc != 0) {
			break
		}
		var l_basketNode int64 = jm_createElement_1__hS(l_document, BasketData__sget_BASKET())
		_ = l_basketNode
		if (jexc != 0) {
			break
		}
		var l_totalNumberNode int64 = jm_createElement_1__hS(l_document, SearchData__sget_TOTAL_NUMBER_ITEMS())
		_ = l_totalNumberNode
		if (jexc != 0) {
			break
		}
		var l_totalNumberTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(jm_getNumberOfItems_0(l_basketInterface)))
		_ = l_totalNumberTextNode
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_totalNumberNode, l_totalNumberTextNode)
		if (jexc != 0) {
			break
		}
		var l_totalWeightNode int64 = jm_createElement_1__hS(l_document, BasketData__sget_TOTALWEIGHT())
		_ = l_totalWeightNode
		if (jexc != 0) {
			break
		}
		var l_totalWeightTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(jm_getTotalWeight_0(l_basketInterface)))
		_ = l_totalWeightTextNode
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_totalWeightNode, l_totalWeightTextNode)
		if (jexc != 0) {
			break
		}
		var l_subTotalNode int64 = jm_createElement_1__hS(l_document, BasketData__sget_SUBTOTAL())
		_ = l_subTotalNode
		if (jexc != 0) {
			break
		}
		var l_subTotalTextNode int64 = jm_createTextNode_1__hS(l_document, jm_toString_0(jm_getSubTotal_0(l_basketInterface)))
		_ = l_subTotalTextNode
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_subTotalNode, l_subTotalTextNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_basketNode, l_totalNumberNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_basketNode, l_totalWeightNode)
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hO(l_basketNode, l_subTotalNode)
		if (jexc != 0) {
			break
		}
		return l_basketNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(MiniBasketView__uget_logUtil(this), jgetf_FAILURE(MiniBasketView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func MiniBasketView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MiniBasketView__m_view_0(this int64) int64 {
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
			jm_put_4__hSOSU(MiniBasketView__uget_logUtil(this), jgetf_EXCEPTION(MiniBasketView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_31561f353a43 int64 = 0

