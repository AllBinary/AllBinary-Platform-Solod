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
// jclass RootContextView extends HttpStoreComponentView implements TransformTemplateInterface
// jfield RootContextView logUtil
var RootContextView__sinit int64 = 0
func RootContextView__clinit() int64 {
	if (RootContextView__sinit != 0) {
		return 0
	}
	RootContextView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func RootContextView__initFields(this int64) int64 {
	RootContextView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootContextView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	RootContextView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(RootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_cd602bfc894f, "RootContextView()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func RootContextView__new_1(p_transformInfoInterface int64) int64 {
	RootContextView__clinit()
	var this int64 = jnew(jcid_RootContextView, jsize_RootContextView)
	_ = this
	RootContextView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RootContextView__m_view_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(RootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(jm_getTransformInfoInterface_0(this))), this, jr_literal(&jls_31561f353a43, "view()"))
			if (jexc != 0) {
				break
			}
		}
		var l_viewName int64 = jm_getName_0(this)
		_ = l_viewName
		if (jexc != 0) {
			break
		}
		var l_componentInterface int64 = jm_getInstance_3__hUSU(TransformFactory__s_getInstance_0(), RootContextView__uget_abeClientInformation(this), l_viewName, jm_getTransformInfoInterface_0(this))
		_ = l_componentInterface
		if (jexc != 0) {
			break
		}
		return jm_view_0(l_componentInterface)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RootContextView__uget_logUtil(this), jgetf_EXCEPTION(RootContextView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
func RootContextView__m_getName_0(this int64) int64 {
	for {
		var l_objectConfig int64 = NoTemplateTransformInfoObjectConfig__new_2(jm_getTransformInfoInterface_0(this), jm_toXmlDoc_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this))))
		_ = l_objectConfig
		if (jexc != 0) {
			break
		}
		var l_componentsVector int64 = jm_getTransforms_0(l_objectConfig)
		_ = l_componentsVector
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_size_0(l_componentsVector) == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_44d0f635c9eb, "Template View Not Set - No Components")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_size_0(l_componentsVector) > 1))) {
			jthrow(Exception__new_1(jr_concat(jr_literal(&jls_ee74a046e8a1, "To Many Root Template Views: "), jr_strOfLong(jm_size_0(l_componentsVector)))))
			if (jexc != 0) {
				break
			}
		}
		var l_transformInfoInterface int64 = jm_get_1__hI(l_componentsVector, 0)
		_ = l_transformInfoInterface
		if (jexc != 0) {
			break
		}
		var l_viewName int64 = jm_getName_0(l_transformInfoInterface)
		_ = l_viewName
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(RootContextView__uget_logUtil(this), jr_concat(jr_literal(&jls_f75f97f43455, "Root Template With View Name: "), l_viewName), this, jr_literal(&jls_515b6eb0b19a, "getName()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_viewName)) {
			jthrow(Exception__new_1(jr_literal(&jls_806b3dd35d82, "Template View Not Set - No View Name")))
			if (jexc != 0) {
				break
			}
		}
		return l_viewName
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RootContextView__uget_logUtil(this), jgetf_EXCEPTION(RootContextView__uget_commonStrings(this)), this, jr_literal(&jls_515b6eb0b19a, "getName()"), l_e)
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
var jls_cd602bfc894f int64 = 0
var jls_31561f353a43 int64 = 0
var jls_44d0f635c9eb int64 = 0
var jls_ee74a046e8a1 int64 = 0
var jls_f75f97f43455 int64 = 0
var jls_515b6eb0b19a int64 = 0
var jls_806b3dd35d82 int64 = 0

