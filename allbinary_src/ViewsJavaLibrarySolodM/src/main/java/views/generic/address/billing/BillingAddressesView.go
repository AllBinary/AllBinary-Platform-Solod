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
// jpackage views.generic.address.billing
// jclass BillingAddressesView extends HttpStoreComponentView implements DomNodeInterface
// jfield BillingAddressesView logUtil request streetAddresses
var BillingAddressesView__sinit int64 = 0
func BillingAddressesView__clinit() int64 {
	if (BillingAddressesView__sinit != 0) {
		return 0
	}
	BillingAddressesView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func BillingAddressesView__initFields(this int64) int64 {
	BillingAddressesView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	BillingAddressesView__initFields(this)
	var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
	_ = l_httpTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	BillingAddressesView__uset_request(this, jm_getRequest_0(jm_getPageContext_0(l_httpTransformInfoInterface)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesView__new_1(p_transformInfoInterface int64) int64 {
	BillingAddressesView__clinit()
	var this int64 = jnew(jcid_BillingAddressesView, jsize_BillingAddressesView)
	_ = this
	BillingAddressesView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BillingAddressesView__m_getRequest_0(this int64) int64 {
	return BillingAddressesView__uget_request(this)
	return 0
	return 0
}
func BillingAddressesView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_billingAddressesNode int64 = jm_createElement_1__hS(l_document, BillingAddressData__sget_MULTIPLE())
		_ = l_billingAddressesNode
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(BillingAddressesView__uget_streetAddresses(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71372 bool = true
			_ = jfirst_N71372
			for {
				if (!jfirst_N71372) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71372 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_streetAddress int64 = jm_get_1__hI(BillingAddressesView__uget_streetAddresses(this), l_index)
				_ = l_streetAddress
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hU(l_billingAddressesNode, jm_toXmlNode_1__hO(l_streetAddress, l_document))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_billingAddressesNode, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, StreetAddressData__sget_NUMBEROFADDRESSES(), jm_toString_0(Integer__new_1(jm_size_0(BillingAddressesView__uget_streetAddresses(this))))))
		if (jexc != 0) {
			break
		}
		return l_billingAddressesNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BillingAddressesView__uget_logUtil(this), jgetf_FAILURE(BillingAddressesView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesView__m_view_0(this int64) int64 {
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
			jm_put_4__hSOSU(BillingAddressesView__uget_logUtil(this), jgetf_EXCEPTION(BillingAddressesView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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

