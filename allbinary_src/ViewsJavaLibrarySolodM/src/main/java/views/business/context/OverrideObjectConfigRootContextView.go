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
// jclass OverrideObjectConfigRootContextView extends HttpStoreComponentView
// jfield OverrideObjectConfigRootContextView logUtil
var OverrideObjectConfigRootContextView__sinit int64 = 0
func OverrideObjectConfigRootContextView__clinit() int64 {
	if (OverrideObjectConfigRootContextView__sinit != 0) {
		return 0
	}
	OverrideObjectConfigRootContextView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func OverrideObjectConfigRootContextView__initFields(this int64) int64 {
	OverrideObjectConfigRootContextView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OverrideObjectConfigRootContextView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	OverrideObjectConfigRootContextView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(OverrideObjectConfigRootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_fef678d94b62, "OverrideObjectRootContextView()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func OverrideObjectConfigRootContextView__new_1(p_transformInfoInterface int64) int64 {
	OverrideObjectConfigRootContextView__clinit()
	var this int64 = jnew(jcid_OverrideObjectConfigRootContextView, jsize_OverrideObjectConfigRootContextView)
	_ = this
	OverrideObjectConfigRootContextView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OverrideObjectConfigRootContextView__m_view_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OverrideObjectConfigRootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(jm_getTransformInfoInterface_0(this))), this, jr_literal(&jls_31561f353a43, "view()"))
			if (jexc != 0) {
				break
			}
		}
		var l_rootTransformInfoInterface int64 = TransformInfoHttp__new_1(jm_getTransformInfoInterface_0(this))
		_ = l_rootTransformInfoInterface
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getStoreName_0(jm_getTransformInfoInterface_0(this)))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_nameStart int64 = jm_toString_0(l_stringBuffer)
		_ = l_nameStart
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_indexOf_1__hS(jm_getName_0(jm_getTransformInfoInterface_0(this)), GeneratorTransformInfoData__sget_NAME()) > 0))) {
			jm_setName_1__hS(l_rootTransformInfoInterface, jr_concat(l_nameStart, GeneratorTransformInfoData__sget_NAME()))
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jm_indexOf_1__hS(jm_getName_0(jm_getTransformInfoInterface_0(this)), RootTransformInfoData__sget_NAME()) > 0))) {
			jm_setName_1__hS(l_rootTransformInfoInterface, jr_concat(l_nameStart, RootTransformInfoData__sget_NAME()))
			if (jexc != 0) {
				break
			}
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_91c7217f7ec5, "Override Currently Not Supported")))
			if (jexc != 0) {
				break
			}
		}
		var l_overrideObjectConfigDocument int64 = jm_toXmlDoc_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this)))
		_ = l_overrideObjectConfigDocument
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OverrideObjectConfigRootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_55d1d72c366d, "Retrieved OverrideObjectConfig: "), XmlDocumentHelper__s_toString_1__hO(l_overrideObjectConfigDocument)), this, jr_literal(&jls_31561f353a43, "view()"))
			if (jexc != 0) {
				break
			}
		}
		var l_transformFactory int64 = TransformFactory__s_getInstance_0()
		_ = l_transformFactory
		if (jexc != 0) {
			break
		}
		var l_rootComponentInterface int64 = jm_getInstance_3__hUSO(l_transformFactory, OverrideObjectConfigRootContextView__uget_abeClientInformation(this), jm_getName_0(l_rootTransformInfoInterface), l_rootTransformInfoInterface)
		_ = l_rootComponentInterface
		if (jexc != 0) {
			break
		}
		var l_transformTemplateInterface int64 = l_rootComponentInterface
		_ = l_transformTemplateInterface
		var l_componentInterface int64 = jm_getInstance_3__hUSU(l_transformFactory, OverrideObjectConfigRootContextView__uget_abeClientInformation(this), jm_getName_0(l_transformTemplateInterface), jm_getTransformInfoInterface_0(l_rootComponentInterface))
		_ = l_componentInterface
		if (jexc != 0) {
			break
		}
		var l_transformInfoObjectConfigInterface int64 = jm_getInstance_3__hUUO(TransformInfoObjectConfigAndManipulatorFactory__s_getInstance_0(), OverrideObjectConfigRootContextView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(l_componentInterface), l_overrideObjectConfigDocument)
		_ = l_transformInfoObjectConfigInterface
		if (jexc != 0) {
			break
		}
		jm_setObjectConfigInterface_1__hO(jm_getTransformInfoInterface_0(l_componentInterface), l_transformInfoObjectConfigInterface)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(OverrideObjectConfigRootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_08a0f3e6df73, "Set OverrideObjectConfig: "), jm_toString_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(l_componentInterface)))), this, jr_literal(&jls_31561f353a43, "view()"))
			if (jexc != 0) {
				break
			}
		}
		return jm_view_0(l_componentInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(OverrideObjectConfigRootContextView__uget_logUtil(this), jgetf_EXCEPTION(OverrideObjectConfigRootContextView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_fef678d94b62 int64 = 0
var jls_31561f353a43 int64 = 0
var jls_91c7217f7ec5 int64 = 0
var jls_55d1d72c366d int64 = 0
var jls_08a0f3e6df73 int64 = 0

