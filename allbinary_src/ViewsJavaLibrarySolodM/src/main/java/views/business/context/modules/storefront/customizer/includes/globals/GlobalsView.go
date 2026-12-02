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
// jpackage views.business.context.modules.storefront.customizer.includes.globals
// jclass GlobalsView extends HttpStoreComponentView implements DomNodeInterface
// jfield GlobalsView logUtil globalsValidation
var GlobalsView__sinit int64 = 0
func GlobalsView__clinit() int64 {
	if (GlobalsView__sinit != 0) {
		return 0
	}
	GlobalsView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func GlobalsView__initFields(this int64) int64 {
	GlobalsView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GlobalsView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	GlobalsView__initFields(this)
	GlobalsView__uset_globalsValidation(this, GlobalsValidation__new_1(jm_getStoreName_0(jm_getWeblisketSession_0(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GlobalsView__new_1(p_transformInfoInterface int64) int64 {
	GlobalsView__clinit()
	var this int64 = jnew(jcid_GlobalsView, jsize_GlobalsView)
	_ = this
	GlobalsView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GlobalsView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, GlobalsView__uget_globalsValidation(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GlobalsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		return jm_toXmlNode_1__hO(GlobalsView__uget_globalsValidation(this), l_document)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(GlobalsView__uget_logUtil(this), jgetf_FAILURE(GlobalsView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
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
func GlobalsView__m_view_0(this int64) int64 {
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
			jm_put_4__hSOSU(GlobalsView__uget_logUtil(this), jgetf_EXCEPTION(GlobalsView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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

