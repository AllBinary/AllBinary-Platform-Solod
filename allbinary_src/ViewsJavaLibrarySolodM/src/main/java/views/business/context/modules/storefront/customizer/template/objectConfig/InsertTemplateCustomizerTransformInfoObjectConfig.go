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
// jclass InsertTemplateCustomizerTransformInfoObjectConfig extends NoTemplateTransformInfoObjectConfig
// jfield InsertTemplateCustomizerTransformInfoObjectConfig logUtil
var InsertTemplateCustomizerTransformInfoObjectConfig__sinit int64 = 0
func InsertTemplateCustomizerTransformInfoObjectConfig__clinit() int64 {
	if (InsertTemplateCustomizerTransformInfoObjectConfig__sinit != 0) {
		return 0
	}
	InsertTemplateCustomizerTransformInfoObjectConfig__sinit = 1
	NoTemplateTransformInfoObjectConfig__clinit()
	return 0
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__initFields(this int64) int64 {
	InsertTemplateCustomizerTransformInfoObjectConfig__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	NoTemplateTransformInfoObjectConfig__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InsertTemplateCustomizerTransformInfoObjectConfig__initFields(this)
	return 0
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__new_1(p_transformInfoInterface int64) int64 {
	InsertTemplateCustomizerTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_InsertTemplateCustomizerTransformInfoObjectConfig, jsize_InsertTemplateCustomizerTransformInfoObjectConfig)
	_ = this
	InsertTemplateCustomizerTransformInfoObjectConfig__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__init_2(this int64, p_transformInfoInterface int64, p_document int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_document int64 = p_document
	_ = l_document
	NoTemplateTransformInfoObjectConfig__init_2(this, l_transformInfoInterface, l_document)
	if (jexc != 0) {
		return 0
	}
	InsertTemplateCustomizerTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hU(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__new_2(p_transformInfoInterface int64, p_document int64) int64 {
	InsertTemplateCustomizerTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_InsertTemplateCustomizerTransformInfoObjectConfig, jsize_InsertTemplateCustomizerTransformInfoObjectConfig)
	_ = this
	InsertTemplateCustomizerTransformInfoObjectConfig__init_2(this, p_transformInfoInterface, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__init_3(this int64, p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_name int64 = p_name
	_ = l_name
	var l_type int64 = p_type
	_ = l_type
	NoTemplateTransformInfoObjectConfig__init_3(this, l_transformInfoInterface, l_name, l_type)
	if (jexc != 0) {
		return 0
	}
	InsertTemplateCustomizerTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hU(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__new_3(p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	InsertTemplateCustomizerTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_InsertTemplateCustomizerTransformInfoObjectConfig, jsize_InsertTemplateCustomizerTransformInfoObjectConfig)
	_ = this
	InsertTemplateCustomizerTransformInfoObjectConfig__init_3(this, p_transformInfoInterface, p_name, p_type)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertTemplateCustomizerTransformInfoObjectConfig__m_set_1__pS(this int64, p_aParentViewName int64) int64 {
	var l_aParentViewName int64 = p_aParentViewName
	_ = l_aParentViewName
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(InsertTemplateCustomizerTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_63b3991fa0e8, "Setting: "), l_aParentViewName), this, jr_literal(&jls_e5bd456ecf58, "set()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_document int64 = jm_toXmlDoc_0(this)
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_parentComponentsNodeList int64 = jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(TransformInfosData__s_getInstance_0()))
	_ = l_parentComponentsNodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_parentComponentsNodeList != 0))) && jt(jb((jm_getLength_0(l_parentComponentsNodeList) > 0)))))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertTemplateCustomizerTransformInfoObjectConfig__uget_logUtil(this), jr_literal(&jls_ef955a8cd334, "Replacing"), this, jr_literal(&jls_e5bd456ecf58, "set()"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_componentNode int64 = jm_item_1__hI(jm_getChildNodes_0(jm_item_1__hI(l_parentComponentsNodeList, 0)), 0)
		_ = l_componentNode
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_componentNode != 0))) {
			jm_removeChild_1__hO(l_document, l_componentNode)
			if (jexc != 0) {
				return 0
			}
		}
		jm_appendChild_1__hU(jm_item_1__hI(l_parentComponentsNodeList, 0), jm_toXmlNode_1__hO(TransformInfoDomNodeView__new_1(l_aParentViewName), l_document))
		if (jexc != 0) {
			return 0
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertTemplateCustomizerTransformInfoObjectConfig__uget_logUtil(this), jr_literal(&jls_2c3edb97f0b8, "Setting"), this, jr_literal(&jls_e5bd456ecf58, "set()"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_objectConfigNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
		_ = l_objectConfigNode
		if (jexc != 0) {
			return 0
		}
		var l_parentComponentsNode int64 = jm_createElement_1__hS(l_document, jgetf_NAME(TransformInfosData__s_getInstance_0()))
		_ = l_parentComponentsNode
		if (jexc != 0) {
			return 0
		}
		jm_appendChild_1__hO(l_objectConfigNode, l_parentComponentsNode)
		if (jexc != 0) {
			return 0
		}
		var l_transformInfoDomNodeView int64 = TransformInfoDomNodeView__new_1(l_aParentViewName)
		_ = l_transformInfoDomNodeView
		if (jexc != 0) {
			return 0
		}
		jm_appendChild_1__hU(l_parentComponentsNode, jm_toXmlNode_1__hO(l_transformInfoDomNodeView, l_document))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_63b3991fa0e8 int64 = 0
var jls_e5bd456ecf58 int64 = 0
var jls_ef955a8cd334 int64 = 0
var jls_2c3edb97f0b8 int64 = 0

