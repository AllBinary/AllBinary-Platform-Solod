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
// jpackage org.allbinary.business.user.commerce.shipping.modules
// jclass PickUpShippingModuleView extends PickUpShippingModule implements DomNodeInterface
// jfield PickUpShippingModuleView logUtil
var PickUpShippingModuleView__sinit int64 = 0
func PickUpShippingModuleView__clinit() int64 {
	if (PickUpShippingModuleView__sinit != 0) {
		return 0
	}
	PickUpShippingModuleView__sinit = 1
	PickUpShippingModule__clinit()
	return 0
	return 0
}
func PickUpShippingModuleView__initFields(this int64) int64 {
	PickUpShippingModuleView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PickUpShippingModuleView__init_0(this int64) int64 {
	PickUpShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PickUpShippingModuleView__initFields(this)
	return 0
	return 0
}
func PickUpShippingModuleView__new_0() int64 {
	PickUpShippingModuleView__clinit()
	var this int64 = jnew(jcid_PickUpShippingModuleView, jsize_PickUpShippingModuleView)
	_ = this
	PickUpShippingModuleView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PickUpShippingModuleView__m_isValid_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PickUpShippingModuleView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PickUpShippingModuleView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func PickUpShippingModuleView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PickUpShippingModuleView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_shippingMethodNode int64 = jm_createElement_1__hS(l_document, ShippingMethodData__sget_NAME())
		_ = l_shippingMethodNode
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_shippingMethodNode, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, ShippingMethodData__sget_NAME(), jm_getName_0(this)))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_shippingMethodNode, ModDomHelper__s_createNameValueNodes_3__hOSU(l_document, ShippingMethodData__sget_DESCRIPTION(), jm_getDescription_0(this)))
		if (jexc != 0) {
			break
		}
		return l_shippingMethodNode
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PickUpShippingModuleView__uget_logUtil(this), jgetf_EXCEPTION(PickUpShippingModuleView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func PickUpShippingModuleView__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PickUpShippingModuleView__m_view_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_8cdc0846775d int64 = 0

