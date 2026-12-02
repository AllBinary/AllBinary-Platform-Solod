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
// jpackage views.business.context.modules.storefront.customizer.template.objectConfig
// jclass NoTemplateTransformInfoObjectConfig extends TransformInfoObjectConfig
// jfield NoTemplateTransformInfoObjectConfig logUtil
var NoTemplateTransformInfoObjectConfig__sinit int64 = 0
func NoTemplateTransformInfoObjectConfig__clinit() int64 {
	if (NoTemplateTransformInfoObjectConfig__sinit != 0) {
		return 0
	}
	NoTemplateTransformInfoObjectConfig__sinit = 1
	TransformInfoObjectConfig__clinit()
	return 0
	return 0
}
func NoTemplateTransformInfoObjectConfig__initFields(this int64) int64 {
	NoTemplateTransformInfoObjectConfig__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NoTemplateTransformInfoObjectConfig__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	TransformInfoObjectConfig__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	NoTemplateTransformInfoObjectConfig__initFields(this)
	return 0
	return 0
}
func NoTemplateTransformInfoObjectConfig__new_1(p_transformInfoInterface int64) int64 {
	NoTemplateTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_NoTemplateTransformInfoObjectConfig, jsize_NoTemplateTransformInfoObjectConfig)
	_ = this
	NoTemplateTransformInfoObjectConfig__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoTemplateTransformInfoObjectConfig__init_2(this int64, p_transformInfoInterface int64, p_document int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_document int64 = p_document
	_ = l_document
	TransformInfoObjectConfig__init_2(this, l_transformInfoInterface, l_document)
	if (jexc != 0) {
		return 0
	}
	NoTemplateTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hO(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NoTemplateTransformInfoObjectConfig__new_2(p_transformInfoInterface int64, p_document int64) int64 {
	NoTemplateTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_NoTemplateTransformInfoObjectConfig, jsize_NoTemplateTransformInfoObjectConfig)
	_ = this
	NoTemplateTransformInfoObjectConfig__init_2(this, p_transformInfoInterface, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoTemplateTransformInfoObjectConfig__init_3(this int64, p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_name int64 = p_name
	_ = l_name
	var l_type int64 = p_type
	_ = l_type
	TransformInfoObjectConfig__init_3(this, l_transformInfoInterface, l_name, l_type)
	if (jexc != 0) {
		return 0
	}
	NoTemplateTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hO(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NoTemplateTransformInfoObjectConfig__new_3(p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	NoTemplateTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_NoTemplateTransformInfoObjectConfig, jsize_NoTemplateTransformInfoObjectConfig)
	_ = this
	NoTemplateTransformInfoObjectConfig__init_3(this, p_transformInfoInterface, p_name, p_type)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NoTemplateTransformInfoObjectConfig__m_generate_1__pO(this int64, p_objectConfigDocument int64) int64 {
	var l_objectConfigDocument int64 = p_objectConfigDocument
	_ = l_objectConfigDocument
	var l_docString int64 = XmlDocumentHelper__s_toString_1__hO(l_objectConfigDocument)
	_ = l_docString
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NoTemplateTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_c10e178b2e63, "Initial ObjectConfig: "), l_docString), this, jr_literal(&jls_b5436f0eafb3, "generate()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_storeName int64 = jm_getStoreName_0(jm_getTransformInfoInterface_0(this))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	var l_viewName int64 = jm_getName_0(jm_getTransformInfoInterface_0(this))
	_ = l_viewName
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_VARKEY int64 = jgetf_VARKEY(TransformInfoObjectConfigData__s_getInstance_0())
	_ = l_VARKEY
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_concat(l_VARKEY, jgetf_NAME(StoreFrontData__s_getInstance_0())), l_storeName)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_concat(l_VARKEY, jgetf_OWNER(TransformInfoData__s_getInstance_0())), l_viewName)
	if (jexc != 0) {
		return 0
	}
	var l_pageName int64 = jm_getPageNameHack_2__hSS(TransformTemplateCustomizerUtil__s_getInstance_0(), jm_getName_0(jm_getTransformInfoInterface_0(this)), jm_getStoreName_0(jm_getTransformInfoInterface_0(this)))
	_ = l_pageName
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_concat(l_VARKEY, jgetf_PARTIAL(TransformInfoData__s_getInstance_0())), l_pageName)
	if (jexc != 0) {
		return 0
	}
	var l_replace int64 = Replace__new_1(l_hashMap)
	_ = l_replace
	if (jexc != 0) {
		return 0
	}
	var l_newObjectConfigDocument int64 = DomDocumentHelper__s_create_1__hS(jm_all_1__hS(l_replace, l_docString))
	_ = l_newObjectConfigDocument
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NoTemplateTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_74179efdd0d0, "Final ObjectConfig: "), XmlDocumentHelper__s_toString_1__hO(l_newObjectConfigDocument)), this, jr_literal(&jls_b5436f0eafb3, "generate()"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_newObjectConfigDocument
	return 0
	return 0
}
var jls_c10e178b2e63 int64 = 0
var jls_b5436f0eafb3 int64 = 0
var jls_74179efdd0d0 int64 = 0

