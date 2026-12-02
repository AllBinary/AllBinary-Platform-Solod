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
// jpackage views.business.context.modules.storefront.customizer.bodies.generic
// jclass GenericBodyCustomizerView extends HttpStoreComponentView implements DomNodeInterface
// jfield GenericBodyCustomizerView logUtil body
var GenericBodyCustomizerView__sinit int64 = 0
var GenericBodyCustomizerView__sv_NAME int64 = 0
func GenericBodyCustomizerView__sget_NAME() int64 {
	GenericBodyCustomizerView__clinit()
	return GenericBodyCustomizerView__sv_NAME
	return 0
}
func GenericBodyCustomizerView__sset_NAME(v int64) int64 {
	GenericBodyCustomizerView__clinit()
	GenericBodyCustomizerView__sv_NAME = v
	return v
	return 0
}
func GenericBodyCustomizerView__clinit() int64 {
	if (GenericBodyCustomizerView__sinit != 0) {
		return 0
	}
	GenericBodyCustomizerView__sinit = 1
	HttpStoreComponentView__clinit()
	GenericBodyCustomizerView__sv_NAME = jr_literal(&jls_fa1f59a407fd, "None")
	return 0
	return 0
}
func GenericBodyCustomizerView__initFields(this int64) int64 {
	GenericBodyCustomizerView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericBodyCustomizerView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	GenericBodyCustomizerView__initFields(this)
	return 0
	return 0
}
func GenericBodyCustomizerView__new_1(p_transformInfoInterface int64) int64 {
	GenericBodyCustomizerView__clinit()
	var this int64 = jnew(jcid_GenericBodyCustomizerView, jsize_GenericBodyCustomizerView)
	_ = this
	GenericBodyCustomizerView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GenericBodyCustomizerView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, GenericBodyCustomizerView__uget_body(this))
	if (jexc != 0) {
		return 0
	}
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GenericBodyCustomizerView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_pageName int64 = jm_getPageNameHack_2__hSS(TransformTemplateCustomizerUtil__s_getInstance_0(), jm_getName_0(jm_getTransformInfoInterface_0(this)), jm_getStoreName_0(jm_getWeblisketSession_0(this)))
	_ = l_pageName
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_pageName)) {
		l_pageName = GenericBodyCustomizerView__sget_NAME()
	}
	return ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(PageData__s_getInstance_0()), l_pageName)
	return 0
	return 0
}
func GenericBodyCustomizerView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		var l_success int64 = XmlDocumentHelper__s_toString_1__hU(jm_getDoc_0(this))
		_ = l_success
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_translate_1__hS(StoreTransformer__new_2(GenericBodyCustomizerView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this)), l_success)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return StringEscapeUtils__s_unescapeHtml3_1__hS(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(GenericBodyCustomizerView__uget_logUtil(this), jgetf_EXCEPTION(GenericBodyCustomizerView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_fa1f59a407fd int64 = 0
var jls_31561f353a43 int64 = 0

