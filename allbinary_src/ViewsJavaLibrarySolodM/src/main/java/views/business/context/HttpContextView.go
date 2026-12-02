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
// jpackage views.business.context
// jclass HttpContextView extends HttpComponentView
// jfield HttpContextView logUtil commonStrings
var HttpContextView__sinit int64 = 0
func HttpContextView__clinit() int64 {
	if (HttpContextView__sinit != 0) {
		return 0
	}
	HttpContextView__sinit = 1
	HttpComponentView__clinit()
	return 0
	return 0
}
func HttpContextView__initFields(this int64) int64 {
	HttpContextView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	HttpContextView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HttpContextView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	HttpContextView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(HttpContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jgetf_CONSTRUCTOR(HttpContextView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setTransformDocumentInterface_1__hU(this, TransformHttpRequestDocumentFactory__s_getInstance_2__hUU(jm_getPageContext_0(this), jm_getWeblisketSession_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func HttpContextView__new_1(p_transformInfoInterface int64) int64 {
	HttpContextView__clinit()
	var this int64 = jnew(jcid_HttpContextView, jsize_HttpContextView)
	_ = this
	HttpContextView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HttpContextView__m_view_0(this int64) int64 {
	for {
		jm_toXmlDoc_0(this)
		if (jexc != 0) {
			break
		}
		var l_success int64 = XmlDocumentHelper__s_toString_1__hU(jm_getDoc_0(this))
		_ = l_success
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_translate_1__hS(ContextTransformer__new_2(HttpContextView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this)), l_success)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(HttpContextView__uget_logUtil(this), jgetf_EXCEPTION(HttpContextView__uget_commonStrings(this)), this, jr_literal(&jls_083325d7625d, "view"), l_e)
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
var jls_95d0474112b5 int64 = 0
var jls_083325d7625d int64 = 0

