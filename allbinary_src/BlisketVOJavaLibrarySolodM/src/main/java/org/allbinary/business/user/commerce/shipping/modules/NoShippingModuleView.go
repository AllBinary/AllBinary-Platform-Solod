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
// jclass NoShippingModuleView extends NoShippingModule implements DomNodeInterface
// jfield NoShippingModuleView logUtil
var NoShippingModuleView__sinit int64 = 0
func NoShippingModuleView__clinit() int64 {
	if (NoShippingModuleView__sinit != 0) {
		return 0
	}
	NoShippingModuleView__sinit = 1
	NoShippingModule__clinit()
	return 0
	return 0
}
func NoShippingModuleView__initFields(this int64) int64 {
	NoShippingModuleView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NoShippingModuleView__init_0(this int64) int64 {
	NoShippingModule__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NoShippingModuleView__initFields(this)
	return 0
	return 0
}
func NoShippingModuleView__new_0() int64 {
	NoShippingModuleView__clinit()
	var this int64 = jnew(jcid_NoShippingModuleView, jsize_NoShippingModuleView)
	_ = this
	NoShippingModuleView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoShippingModuleView__m_isValid_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NoShippingModuleView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NoShippingModuleView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func NoShippingModuleView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NoShippingModuleView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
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
			jm_put_4__hSOSU(NoShippingModuleView__uget_logUtil(this), jgetf_EXCEPTION(NoShippingModuleView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func NoShippingModuleView__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NoShippingModuleView__m_view_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_8cdc0846775d int64 = 0

