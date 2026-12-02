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
// jpackage views.business.context.modules.storefront.generator
// jclass PreviewGeneratorStoreFrontContextView extends GeneratorStoreFrontContextView
// jfield PreviewGeneratorStoreFrontContextView logUtil
var PreviewGeneratorStoreFrontContextView__sinit int64 = 0
func PreviewGeneratorStoreFrontContextView__clinit() int64 {
	if (PreviewGeneratorStoreFrontContextView__sinit != 0) {
		return 0
	}
	PreviewGeneratorStoreFrontContextView__sinit = 1
	GeneratorStoreFrontContextView__clinit()
	return 0
	return 0
}
func PreviewGeneratorStoreFrontContextView__initFields(this int64) int64 {
	PreviewGeneratorStoreFrontContextView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PreviewGeneratorStoreFrontContextView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	GeneratorStoreFrontContextView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PreviewGeneratorStoreFrontContextView__initFields(this)
	return 0
	return 0
}
func PreviewGeneratorStoreFrontContextView__new_1(p_transformInfoInterface int64) int64 {
	PreviewGeneratorStoreFrontContextView__clinit()
	var this int64 = jnew(jcid_PreviewGeneratorStoreFrontContextView, jsize_PreviewGeneratorStoreFrontContextView)
	_ = this
	PreviewGeneratorStoreFrontContextView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PreviewGeneratorStoreFrontContextView__m_view_0(this int64) int64 {
	for {
		var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
		_ = l_httpTransformInfoInterface
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jgetf_PARTIAL(TransformInfoData__s_getInstance_0()), jr_concat(jgetf_SPACE(CommonSeps__s_getInstance_0()), jgetf_PREVIEW(TransformInfosData__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		return jm_view_1__hS(this, jgetf_PREVIEW(TransformInfosData__s_getInstance_0()))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PreviewGeneratorStoreFrontContextView__uget_logUtil(this), jgetf_EXCEPTION(PreviewGeneratorStoreFrontContextView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
var jls_31561f353a43 int64 = 0

