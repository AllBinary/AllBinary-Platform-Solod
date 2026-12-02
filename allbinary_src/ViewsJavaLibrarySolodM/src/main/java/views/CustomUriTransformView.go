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
// jpackage views
// jclass CustomUriTransformView extends Object implements TransformInterface
// jfield CustomUriTransformView logUtil commonStrings abeClientInformation transformInfoInterface transformDocumentInterface NO_TYPE
var CustomUriTransformView__sinit int64 = 0
func CustomUriTransformView__clinit() int64 {
	if (CustomUriTransformView__sinit != 0) {
		return 0
	}
	CustomUriTransformView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CustomUriTransformView__initFields(this int64) int64 {
	CustomUriTransformView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CustomUriTransformView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CustomUriTransformView__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CustomUriTransformView__uset_NO_TYPE(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomUriTransformView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomUriTransformView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomUriTransformView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jgetf_CONSTRUCTOR(CustomUriTransformView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setTransformInfoInterface_1__hO(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	jm_setTransformDocumentInterface_1__hU(this, TransformDocumentFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomUriTransformView__new_1(p_transformInfoInterface int64) int64 {
	CustomUriTransformView__clinit()
	var this int64 = jnew(jcid_CustomUriTransformView, jsize_CustomUriTransformView)
	_ = this
	CustomUriTransformView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomUriTransformView__m_getTypeId_0(this int64) int64 {
	return CustomUriTransformView__uget_NO_TYPE(this)
	return 0
	return 0
}
func CustomUriTransformView__m_getTransformInfoInterface_0(this int64) int64 {
	return CustomUriTransformView__uget_transformInfoInterface(this)
	return 0
	return 0
}
func CustomUriTransformView__m_setTransformInfoInterface_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	CustomUriTransformView__uset_transformInfoInterface(this, l_transformInfoInterface)
	return 0
	return 0
}
func CustomUriTransformView__m_getTransformDocumentInterface_0(this int64) int64 {
	return CustomUriTransformView__uget_transformDocumentInterface(this)
	return 0
	return 0
}
func CustomUriTransformView__m_setTransformDocumentInterface_1__pO(this int64, p_transformDocumentInterface int64) int64 {
	var l_transformDocumentInterface int64 = p_transformDocumentInterface
	_ = l_transformDocumentInterface
	CustomUriTransformView__uset_transformDocumentInterface(this, l_transformDocumentInterface)
	return 0
	return 0
}
func CustomUriTransformView__m_toXmlDoc_0(this int64) int64 {
	return jm_getDoc_0(CustomUriTransformView__uget_transformDocumentInterface(this))
	return 0
	return 0
}
func CustomUriTransformView__m_getDoc_0(this int64) int64 {
	var l_document int64 = jm_getDataDocument_0(jm_getTransformInfoInterface_0(this))
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_dataNode int64 = jm_importNode_2__hUZ(jm_getDoc_0(jm_getTransformDocumentInterface_0(this)), jm_getFirstChild_0(l_document), 1)
	_ = l_dataNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_dataNode != 0))) {
		jm_appendChild_1__hO(jm_getBaseNode_0(jm_getTransformDocumentInterface_0(this)), l_dataNode)
		if (jexc != 0) {
			return 0
		}
	}
	return jm_getDoc_0(jm_getTransformDocumentInterface_0(this))
	return 0
	return 0
}
func CustomUriTransformView__m_view_0(this int64) int64 {
	for {
		var l_success int64 = XmlDocumentHelper__s_toString_1__hO(jm_getDoc_0(this))
		_ = l_success
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_translate_1__hS(TransformInfoCustomUriTransformer__new_2(CustomUriTransformView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this)), l_success)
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
			jm_put_4__hSOSU(CustomUriTransformView__uget_logUtil(this), jgetf_EXCEPTION(CustomUriTransformView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_31561f353a43 int64 = 0

