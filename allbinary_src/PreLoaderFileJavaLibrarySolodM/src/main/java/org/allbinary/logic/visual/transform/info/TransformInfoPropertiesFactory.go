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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfoPropertiesFactory extends Object
// jfield TransformInfoPropertiesFactory logUtil
var TransformInfoPropertiesFactory__sinit int64 = 0
var TransformInfoPropertiesFactory__sv_instance int64 = 0
func TransformInfoPropertiesFactory__sget_instance() int64 {
	TransformInfoPropertiesFactory__clinit()
	return TransformInfoPropertiesFactory__sv_instance
	return 0
}
func TransformInfoPropertiesFactory__sset_instance(v int64) int64 {
	TransformInfoPropertiesFactory__clinit()
	TransformInfoPropertiesFactory__sv_instance = v
	return v
	return 0
}
func TransformInfoPropertiesFactory__clinit() int64 {
	if (TransformInfoPropertiesFactory__sinit != 0) {
		return 0
	}
	TransformInfoPropertiesFactory__sinit = 1
	Object__clinit()
	TransformInfoPropertiesFactory__sv_instance = TransformInfoPropertiesFactory__new_0()
	return 0
	return 0
}
func TransformInfoPropertiesFactory__initFields(this int64) int64 {
	TransformInfoPropertiesFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoPropertiesFactory__s_getInstance_0() int64 {
	TransformInfoPropertiesFactory__clinit()
	return TransformInfoPropertiesFactory__sget_instance()
	return 0
	return 0
}
func TransformInfoPropertiesFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoPropertiesFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoPropertiesFactory__new_0() int64 {
	TransformInfoPropertiesFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoPropertiesFactory, jsize_TransformInfoPropertiesFactory)
	_ = this
	TransformInfoPropertiesFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoPropertiesFactory__m_getInstance_1__pO(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	var l_transformInfoChildNodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_transformInfoChildNodeList
	if (jexc != 0) {
		return 0
	}
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	var l_attributes int64 = jm_getAttributes_0(l_node)
	_ = l_attributes
	if (jexc != 0) {
		return 0
	}
	var l_attrNode int64 = jm_getNamedItem_1__hS(l_attributes, jgetf_NAME(l_transformInfoData))
	_ = l_attrNode
	if (jexc != 0) {
		return 0
	}
	var l_name int64 = jm_getValue_0(l_attrNode)
	_ = l_name
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoPropertiesFactory__uget_logUtil(this), jr_concat(jr_concat(jgetf_NEXT(CommonLabels__s_getInstance_0()), jr_literal(&jls_446450f6ab25, " View Name: ")), l_name), this, jr_literal(&jls_8ffaf304dc70, "toTransformInfoPropertiesHashMap()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_labelNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSO(jgetf_LABEL(l_transformInfoData), l_transformInfoChildNodeList)
	_ = l_labelNode
	if (jexc != 0) {
		return 0
	}
	var l_label int64 = DomNodeHelper__s_getTextNodesValue_1__hO(l_labelNode)
	_ = l_label
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_label == 0))) {
		l_label = l_name
	}
	var l_descriptionNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_DESCRIPTION(l_transformInfoData), l_transformInfoChildNodeList)
	_ = l_descriptionNode
	if (jexc != 0) {
		return 0
	}
	var l_description int64 = DomNodeHelper__s_getTextNodesValue_1__hO(l_descriptionNode)
	_ = l_description
	if (jexc != 0) {
		return 0
	}
	var l_objectFileNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_OBJECTFILENAME(l_transformInfoData), l_transformInfoChildNodeList)
	_ = l_objectFileNode
	if (jexc != 0) {
		return 0
	}
	var l_objectFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_objectFileNode)
	_ = l_objectFileName
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigFileNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_OBJECTCONFIGFILENAME(l_transformInfoData), l_transformInfoChildNodeList)
	_ = l_objectConfigFileNode
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_objectConfigFileNode)
	_ = l_objectConfigFileName
	if (jexc != 0) {
		return 0
	}
	var l_templateFileNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_TEMPLATEFILENAME(l_transformInfoData), l_transformInfoChildNodeList)
	_ = l_templateFileNode
	if (jexc != 0) {
		return 0
	}
	var l_templateFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_templateFileNode)
	_ = l_templateFileName
	if (jexc != 0) {
		return 0
	}
	var l_transformInfoProperties int64 = TransformInfoProperties__new_6(l_name, l_label, l_description, l_objectFileName, l_objectConfigFileName, l_templateFileName)
	_ = l_transformInfoProperties
	if (jexc != 0) {
		return 0
	}
	return l_transformInfoProperties
	return 0
	return 0
}
var jls_446450f6ab25 int64 = 0
var jls_8ffaf304dc70 int64 = 0

