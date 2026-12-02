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
// jclass TransformInfoDomNode extends Object
// jfield TransformInfoDomNode logUtil transformInfoInterface mappedName
var TransformInfoDomNode__sinit int64 = 0
func TransformInfoDomNode__clinit() int64 {
	if (TransformInfoDomNode__sinit != 0) {
		return 0
	}
	TransformInfoDomNode__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfoDomNode__initFields(this int64) int64 {
	TransformInfoDomNode__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoDomNode__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoDomNode__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoDomNode__uget_logUtil(this), jr_concat(jr_literal(&jls_8c07d63fa59a, "Constructing TransformInfo From TransformInfoDomNode: "), jr_strOf(jm_getNodeName_0(l_node))), this, jr_literal(&jls_3839cb09145c, "TransformInfoDomNode(Node node)"))
		if (jexc != 0) {
			return 0
		}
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
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getLength_0(l_nodeList) > 1))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dcb176b59d52, "Constructing Complete TransformInfo Node For: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_name)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77657f9bf9a8, " with "))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hU(l_stringBuffer, ji(jm_getLength_0(l_nodeList)))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2dd53fb36036, " children"))
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(TransformInfoDomNode__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_95c784364042, "TransformInfoObjectConfigComponent(Node node)"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_objectFileNameNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_OBJECTFILENAME(l_transformInfoData), l_nodeList)
		_ = l_objectFileNameNode
		if (jexc != 0) {
			return 0
		}
		var l_objectFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_objectFileNameNode)
		_ = l_objectFileName
		if (jexc != 0) {
			return 0
		}
		var l_objectConfigFileNameNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_OBJECTCONFIGFILENAME(l_transformInfoData), l_nodeList)
		_ = l_objectConfigFileNameNode
		if (jexc != 0) {
			return 0
		}
		var l_objectConfigFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_objectConfigFileNameNode)
		_ = l_objectConfigFileName
		if (jexc != 0) {
			return 0
		}
		var l_templateFileNameNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_TEMPLATEFILENAME(l_transformInfoData), l_nodeList)
		_ = l_templateFileNameNode
		if (jexc != 0) {
			return 0
		}
		var l_templateFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_templateFileNameNode)
		_ = l_templateFileName
		if (jexc != 0) {
			return 0
		}
		var l_dataFileNameNode int64 = DomSearchHelper__s_getNode_2__hSO(jgetf_DATAFILENAME(l_transformInfoData), l_nodeList)
		_ = l_dataFileNameNode
		if (jexc != 0) {
			return 0
		}
		var l_dataFileName int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_dataFileNameNode)
		_ = l_dataFileName
		if (jexc != 0) {
			return 0
		}
		TransformInfoDomNode__uset_transformInfoInterface(this, TransformInfo__new_5(l_name, l_objectFileName, l_objectConfigFileName, l_templateFileName, l_dataFileName))
		if (jexc != 0) {
			return 0
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4f1d8fd22d6c, "Constructing Partial TransformInfo Node For: "))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, l_name)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77657f9bf9a8, " with "))
			if (jexc != 0) {
				return 0
			}
			jm_appendint_1__hU(l_stringBuffer, ji(jm_getLength_0(l_nodeList)))
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2dd53fb36036, " children"))
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(TransformInfoDomNode__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_95c784364042, "TransformInfoObjectConfigComponent(Node node)"))
			if (jexc != 0) {
				return 0
			}
		}
		TransformInfoDomNode__uset_transformInfoInterface(this, TransformInfo__new_1(l_name))
		if (jexc != 0) {
			return 0
		}
	}
	var l_templateAttrNode int64 = jm_getNamedItem_1__hS(l_attributes, jgetf_MAPPED(l_transformInfoData))
	_ = l_templateAttrNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_templateAttrNode != 0))) {
		TransformInfoDomNode__uset_mappedName(this, jm_getValue_0(l_templateAttrNode))
		if (jexc != 0) {
			return 0
		}
	} else {
		TransformInfoDomNode__uset_mappedName(this, jm_getName_0(jm_getTransformInfoInterface_0(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfoDomNode__new_1(p_node int64) int64 {
	TransformInfoDomNode__clinit()
	var this int64 = jnew(jcid_TransformInfoDomNode, jsize_TransformInfoDomNode)
	_ = this
	TransformInfoDomNode__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoDomNode__init_b_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoDomNode__initFields(this)
	TransformInfoDomNode__uset_transformInfoInterface(this, l_transformInfoInterface)
	TransformInfoDomNode__uset_mappedName(this, jm_getName_0(l_transformInfoInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoDomNode__new_b_1(p_transformInfoInterface int64) int64 {
	TransformInfoDomNode__clinit()
	var this int64 = jnew(jcid_TransformInfoDomNode, jsize_TransformInfoDomNode)
	_ = this
	TransformInfoDomNode__init_b_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoDomNode__init_2(this int64, p_transformInfoInterface int64, p_mappedName int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_mappedName int64 = p_mappedName
	_ = l_mappedName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoDomNode__initFields(this)
	TransformInfoDomNode__uset_transformInfoInterface(this, l_transformInfoInterface)
	TransformInfoDomNode__uset_mappedName(this, l_mappedName)
	return 0
	return 0
}
func TransformInfoDomNode__new_2(p_transformInfoInterface int64, p_mappedName int64) int64 {
	TransformInfoDomNode__clinit()
	var this int64 = jnew(jcid_TransformInfoDomNode, jsize_TransformInfoDomNode)
	_ = this
	TransformInfoDomNode__init_2(this, p_transformInfoInterface, p_mappedName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoDomNode__init_b_2(this int64, p_name int64, p_mappedName int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_mappedName int64 = p_mappedName
	_ = l_mappedName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoDomNode__initFields(this)
	TransformInfoDomNode__uset_transformInfoInterface(this, TransformInfo__new_1(l_name))
	if (jexc != 0) {
		return 0
	}
	TransformInfoDomNode__uset_mappedName(this, l_mappedName)
	return 0
	return 0
}
func TransformInfoDomNode__new_b_2(p_name int64, p_mappedName int64) int64 {
	TransformInfoDomNode__clinit()
	var this int64 = jnew(jcid_TransformInfoDomNode, jsize_TransformInfoDomNode)
	_ = this
	TransformInfoDomNode__init_b_2(this, p_name, p_mappedName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoDomNode__m_getTransformInfoInterface_0(this int64) int64 {
	return TransformInfoDomNode__uget_transformInfoInterface(this)
	return 0
	return 0
}
func TransformInfoDomNode__m_getMappedName_0(this int64) int64 {
	return TransformInfoDomNode__uget_mappedName(this)
	return 0
	return 0
}
func TransformInfoDomNode__m_getReplaceKey_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_274c04b93774, "<transform:component name=\""))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cb319d246b11, "body"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_542f2721e6c5, "\"/>"))
	if (jexc != 0) {
		return 0
	}
	var l_key int64 = jm_toString_0(l_stringBuffer)
	_ = l_key
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformInfoDomNode__uget_logUtil(this), jr_concat(jr_literal(&jls_60d417de71e1, "Component Key: "), l_key), this, jr_literal(&jls_e125510490ea, "getReplaceKey()"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_key
	return 0
	return 0
}
var jls_8c07d63fa59a int64 = 0
var jls_3839cb09145c int64 = 0
var jls_dcb176b59d52 int64 = 0
var jls_77657f9bf9a8 int64 = 0
var jls_2dd53fb36036 int64 = 0
var jls_95c784364042 int64 = 0
var jls_4f1d8fd22d6c int64 = 0
var jls_274c04b93774 int64 = 0
var jls_cb319d246b11 int64 = 0
var jls_542f2721e6c5 int64 = 0
var jls_60d417de71e1 int64 = 0
var jls_e125510490ea int64 = 0

