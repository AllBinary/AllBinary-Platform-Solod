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
// jpackage org.allbinary.logic.visual.transform.info.objectConfig
// jclass TransformInfoObjectConfig extends Object implements TransformInfoObjectConfigInterface
// jfield TransformInfoObjectConfig logUtil commonStrings ownerTransformInfoInterface document outputTypeName
var TransformInfoObjectConfig__sinit int64 = 0
func TransformInfoObjectConfig__clinit() int64 {
	if (TransformInfoObjectConfig__sinit != 0) {
		return 0
	}
	TransformInfoObjectConfig__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfoObjectConfig__initFields(this int64) int64 {
	TransformInfoObjectConfig__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectConfig__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectConfig__initFields(this)
	TransformInfoObjectConfig__uset_ownerTransformInfoInterface(this, l_transformInfoInterface)
	jm_createDocument_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_684263d75cf3, "TransformInfo: "))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this) != 0))) {
			jm_append_1__hS(l_stringBuffer, jm_getName_0(TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this)))
			if (jexc != 0) {
				return 0
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77d05a0ec59d, "No Owner!?#@"))
			if (jexc != 0) {
				return 0
			}
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_34a1bf0b5908, "\x0aConstructed with document: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_bb60df2936aa, "Constructor(TransformInfoInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__new_1(p_transformInfoInterface int64) int64 {
	TransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectConfig, jsize_TransformInfoObjectConfig)
	_ = this
	TransformInfoObjectConfig__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoObjectConfig__init_2(this int64, p_transformInfoInterface int64, p_document int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_document int64 = p_document
	_ = l_document
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectConfig__initFields(this)
	TransformInfoObjectConfig__uset_ownerTransformInfoInterface(this, l_transformInfoInterface)
	TransformInfoObjectConfig__uset_document(this, l_document)
	var l_node int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(jgetf_NAME(OutputTypeData__s_getInstance_0()), jm_getChildNodes_0(jm_getRootNode_0(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_node != 0))) {
		jm_setOutputTypeName_1__hS(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_node))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_684263d75cf3, "TransformInfo: "))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this) != 0))) {
			jm_append_1__hS(l_stringBuffer, jm_getName_0(TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this)))
			if (jexc != 0) {
				return 0
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77d05a0ec59d, "No Owner!?#@"))
			if (jexc != 0) {
				return 0
			}
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_34a1bf0b5908, "\x0aConstructed with document: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_7e0ea13c8013, "Constructor(TransformInfoInterface, Document)"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__new_2(p_transformInfoInterface int64, p_document int64) int64 {
	TransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectConfig, jsize_TransformInfoObjectConfig)
	_ = this
	TransformInfoObjectConfig__init_2(this, p_transformInfoInterface, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoObjectConfig__init_3(this int64, p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_name int64 = p_name
	_ = l_name
	var l_type int64 = p_type
	_ = l_type
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectConfig__initFields(this)
	TransformInfoObjectConfig__uset_ownerTransformInfoInterface(this, l_transformInfoInterface)
	jm_createDocument_0(this)
	if (jexc != 0) {
		return 0
	}
	var l_configNameAttr int64 = jm_createAttribute_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0()))
	_ = l_configNameAttr
	if (jexc != 0) {
		return 0
	}
	jm_setValue_1__hS(l_configNameAttr, l_name)
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
	_ = l_objectConfigNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_objectConfigNode, l_configNameAttr)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_684263d75cf3, "TransformInfo: "))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this) != 0))) {
			jm_append_1__hS(l_stringBuffer, jm_getName_0(TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this)))
			if (jexc != 0) {
				return 0
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77d05a0ec59d, "No Owner!?#@"))
			if (jexc != 0) {
				return 0
			}
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_34a1bf0b5908, "\x0aConstructed with document: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_5dd89ac8020b, "Constructor(TransformInfoInterface, name, type)"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__new_3(p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	TransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectConfig, jsize_TransformInfoObjectConfig)
	_ = this
	TransformInfoObjectConfig__init_3(this, p_transformInfoInterface, p_name, p_type)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoObjectConfig__m_createDocument_0(this int64) int64 {
	TransformInfoObjectConfig__uset_document(this, DomDocumentHelper__s_create_0())
	if (jexc != 0) {
		return 0
	}
	var l_objectConfigNode int64 = jm_createElement_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0()))
	_ = l_objectConfigNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(TransformInfoObjectConfig__uget_document(this), l_objectConfigNode)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransformInfoInterface_0(this int64) int64 {
	return TransformInfoObjectConfig__uget_ownerTransformInfoInterface(this)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_toXmlDoc_0(this int64) int64 {
	return TransformInfoObjectConfig__uget_document(this)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_setDocument_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	TransformInfoObjectConfig__uset_document(this, l_document)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_containsView_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_objectConfigNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
	_ = l_objectConfigNode
	if (jexc != 0) {
		return 0
	}
	var l_viewNodeList int64 = jm_getChildNodes_0(l_objectConfigNode)
	_ = l_viewNodeList
	if (jexc != 0) {
		return 0
	}
	var l_numberOfViews int64 = jm_getLength_0(l_viewNodeList)
	_ = l_numberOfViews
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73165 bool = true
		_ = jfirst_N73165
		for {
			if (!jfirst_N73165) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73165 = false
			if (!jt(jb((l_index < l_numberOfViews)))) {
				break
			}
			var l_viewNode int64 = jm_item_1__hI(l_viewNodeList, l_index)
			_ = l_viewNode
			if (jexc != 0) {
				break
			}
			var l_viewAttributes int64 = jm_getAttributes_0(l_viewNode)
			_ = l_viewAttributes
			if (jexc != 0) {
				break
			}
			var l_attrNode int64 = jm_getNamedItem_1__hS(l_viewAttributes, jgetf_NAME(TransformInfoData__s_getInstance_0()))
			_ = l_attrNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hU(jm_getName_0(l_transformInfoInterface), jm_getValue_0(l_attrNode)) == 0))) {
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTemplateAttributes_0(this int64) int64 {
	var l_componentNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
	_ = l_componentNode
	if (jexc != 0) {
		return 0
	}
	return jm_getAttributes_0(l_componentNode)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getName_0(this int64) int64 {
	var l_attrNode int64 = jm_getNamedItem_1__hS(jm_getTemplateAttributes_0(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0()))
	_ = l_attrNode
	if (jexc != 0) {
		return 0
	}
	return jm_getValue_0(l_attrNode)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_setName_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_attrNode int64 = jm_getNamedItem_1__hS(jm_getTemplateAttributes_0(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0()))
	_ = l_attrNode
	if (jexc != 0) {
		return 0
	}
	jm_setValue_1__hS(l_attrNode, l_name)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getNodeVector_1__pS(this int64, p_nodeName int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_componentsNodeList int64 = jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), l_nodeName)
	_ = l_componentsNodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_componentsNodeList != 0))) && jt(jb((jm_getLength_0(l_componentsNodeList) > 0)))))) {
		var l_viewNodeVector int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(TransformInfoData__s_getInstance_0()), jm_getChildNodes_0(jm_item_1__hI(l_componentsNodeList, 0)))
		_ = l_viewNodeVector
		if (jexc != 0) {
			return 0
		}
		var l_numberOfViews int64 = jm_size_0(l_viewNodeVector)
		_ = l_numberOfViews
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6c470d397b7, "Number Of "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_nodeName)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_87c3459a172e, " Nodes: "))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hI(l_stringBuffer, l_numberOfViews)
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_b7c48c7c180d, "getNodeVector(nodename)"))
			if (jexc != 0) {
				return 0
			}
		}
		return l_viewNodeVector
	}
	return BasicArrayListD__new_0()
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransformDomNodes_1__pS(this int64, p_nodeName int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_viewVector int64 = BasicArrayListD__new_0()
	_ = l_viewVector
	if (jexc != 0) {
		return 0
	}
	var l_viewNodeVector int64 = jm_getNodeVector_1__hS(this, l_nodeName)
	_ = l_viewNodeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_viewNodeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74757 bool = true
		_ = jfirst_N74757
		for {
			if (!jfirst_N74757) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74757 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_viewNode int64 = jm_get_1__hI(l_viewNodeVector, l_index)
			_ = l_viewNode
			if (jexc != 0) {
				break
			}
			jm_add_1__hO(l_viewVector, TransformInfoDomNode__new_1(l_viewNode))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_viewVector
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransforms_1__pS(this int64, p_nodeName int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_viewVector int64 = BasicArrayListD__new_0()
	_ = l_viewVector
	if (jexc != 0) {
		return 0
	}
	var l_viewNodeVector int64 = jm_getNodeVector_1__hS(this, l_nodeName)
	_ = l_viewNodeVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_viewNodeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75154 bool = true
		_ = jfirst_N75154
		for {
			if (!jfirst_N75154) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75154 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_viewNode int64 = jm_get_1__hI(l_viewNodeVector, l_index)
			_ = l_viewNode
			if (jexc != 0) {
				break
			}
			jm_add_1__hU(l_viewVector, jm_getTransformInfoInterface_0(TransformInfoDomNode__new_1(l_viewNode)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_viewVector
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransformsGroup_1__pS(this int64, p_group int64) int64 {
	var l_group int64 = p_group
	_ = l_group
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_d36bd0c622fd, "Started: "), l_group), this, jr_literal(&jls_00a06b565242, "getTransformsGroup()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_viewVector int64 = BasicArrayListD__new_0()
	_ = l_viewVector
	if (jexc != 0) {
		return 0
	}
	var l_GROUP int64 = jgetf_GROUP(TransformInfosData__s_getInstance_0())
	_ = l_GROUP
	if (jexc != 0) {
		return 0
	}
	var l_componentsNodeList int64 = jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), l_GROUP)
	_ = l_componentsNodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_componentsNodeList != 0))) && jt(jb((jm_getLength_0(l_componentsNodeList) > 0)))))) {
		var l_componentsNode int64 = jm_item_1__hI(l_componentsNodeList, 0)
		_ = l_componentsNode
		if (jexc != 0) {
			return 0
		}
		var l_length int64 = jm_getLength_0(l_componentsNodeList)
		_ = l_length
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76007 bool = true
			_ = jfirst_N76007
			for {
				if (!jfirst_N76007) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76007 = false
				if (!jt(jb((l_index < l_length)))) {
					break
				}
				var l_node int64 = jm_item_1__hI(l_componentsNodeList, l_index)
				_ = l_node
				if (jexc != 0) {
					break
				}
				var l_attributes int64 = jm_getAttributes_0(l_node)
				_ = l_attributes
				if (jexc != 0) {
					break
				}
				var l_attrNode int64 = jm_getNamedItem_1__hS(l_attributes, l_GROUP)
				_ = l_attrNode
				if (jexc != 0) {
					break
				}
				var l_value int64 = jm_getValue_0(l_attrNode)
				_ = l_value
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(l_value, l_group) == 0))) {
					l_componentsNode = l_node
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
		var l_viewNodeVector int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(TransformInfoData__s_getInstance_0()), jm_getChildNodes_0(l_componentsNode))
		_ = l_viewNodeVector
		if (jexc != 0) {
			return 0
		}
		var l_numberOfViews int64 = jm_size_0(l_viewNodeVector)
		_ = l_numberOfViews
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_52adcbfd6354, "Number Of Nodes: "), jr_strOfLong(l_numberOfViews)), this, jr_literal(&jls_00a06b565242, "getTransformsGroup()"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_size int64 = jm_size_0(l_viewNodeVector)
		_ = l_size
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76645 bool = true
			_ = jfirst_N76645
			for {
				if (!jfirst_N76645) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76645 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_viewNode int64 = jm_get_1__hI(l_viewNodeVector, l_index)
				_ = l_viewNode
				if (jexc != 0) {
					break
				}
				jm_add_1__hO(l_viewVector, TransformInfoDomNode__new_1(l_viewNode))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			if jt(jb((l_componentsNodeList == 0))) {
				jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jr_literal(&jls_ef0142aef186, "Number Of Nodes: NULL"), this, jr_literal(&jls_00a06b565242, "getTransformsGroup()"))
				if (jexc != 0) {
					return 0
				}
			} else {
				jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jr_literal(&jls_01c579c155af, "Number Of Nodes: 0"), this, jr_literal(&jls_00a06b565242, "getTransformsGroup()"))
				if (jexc != 0) {
					return 0
				}
			}
		}
	}
	return l_viewVector
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransformDomNodes_0(this int64) int64 {
	return jm_getTransformDomNodes_1__hS(this, jgetf_GROUP(TransformInfosData__s_getInstance_0()))
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getTransforms_0(this int64) int64 {
	return jm_getTransforms_1__hS(this, jgetf_NAME(TransformInfosData__s_getInstance_0()))
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getGroupTransforms_0(this int64) int64 {
	return jm_getTransforms_1__hS(this, jgetf_GROUP(TransformInfosData__s_getInstance_0()))
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getParentTransforms_0(this int64) int64 {
	return jm_getTransforms_1__hS(this, jgetf_PARENT(TransformInfoData__s_getInstance_0()))
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getRootNode_0(this int64) int64 {
	return jm_item_1__hI(jm_getElementsByTagName_1__hS(TransformInfoObjectConfig__uget_document(this), jgetf_NAME(TransformInfoObjectConfigData__s_getInstance_0())), 0)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_setOutputTypeName_1__pS(this int64, p_outputTypeName int64) int64 {
	var l_outputTypeName int64 = p_outputTypeName
	_ = l_outputTypeName
	TransformInfoObjectConfig__uset_outputTypeName(this, l_outputTypeName)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getOutputTypeName_0(this int64) int64 {
	return TransformInfoObjectConfig__uget_outputTypeName(this)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getInputOutputTypeName_0(this int64) int64 {
	var l_node int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(InputOutputTypeData__s_getInstance_0()), jm_getChildNodes_0(jm_getRootNode_0(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return DomNodeHelper__s_getTextNodeValue_1__hO(l_node)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getInputOutputTypeFile_0(this int64) int64 {
	var l_node int64 = DomSearchHelper__s_getNode_2__hUU(jgetf_FILE(InputOutputTypeData__s_getInstance_0()), jm_getChildNodes_0(jm_getRootNode_0(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return DomNodeHelper__s_getTextNodeValue_1__hO(l_node)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_getImportUriPath_0(this int64) int64 {
	var l_node int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_ROOT_IMPORT_URI(XslData__s_getInstance_0()), jm_getChildNodes_0(jm_getRootNode_0(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return DomNodeHelper__s_getTextNodeValue_1__hO(l_node)
	return 0
	return 0
}
func TransformInfoObjectConfig__m_toString_0(this int64) int64 {
	for {
		if jt(jb((TransformInfoObjectConfig__uget_document(this) != 0))) {
			return XmlDocumentHelper__s_toString_1__hO(TransformInfoObjectConfig__uget_document(this))
		} else {
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoObjectConfig__uget_logUtil(this), jr_literal(&jls_8b01cff142cb, "DOM Document error"), this, jgetf_TOSTRING(TransformInfoObjectConfig__uget_commonStrings(this)))
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_684263d75cf3 int64 = 0
var jls_77d05a0ec59d int64 = 0
var jls_34a1bf0b5908 int64 = 0
var jls_bb60df2936aa int64 = 0
var jls_7e0ea13c8013 int64 = 0
var jls_5dd89ac8020b int64 = 0
var jls_b6c470d397b7 int64 = 0
var jls_87c3459a172e int64 = 0
var jls_b7c48c7c180d int64 = 0
var jls_d36bd0c622fd int64 = 0
var jls_00a06b565242 int64 = 0
var jls_52adcbfd6354 int64 = 0
var jls_ef0142aef186 int64 = 0
var jls_01c579c155af int64 = 0
var jls_8b01cff142cb int64 = 0

