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
// jpackage org.allbinary.dom
// jclass DomHelper extends Object
// jfield DomHelper logUtil
var DomHelper__sinit int64 = 0
var DomHelper__sv_instance int64 = 0
func DomHelper__sget_instance() int64 {
	DomHelper__clinit()
	return DomHelper__sv_instance
	return 0
}
func DomHelper__sset_instance(v int64) int64 {
	DomHelper__clinit()
	DomHelper__sv_instance = v
	return v
	return 0
}
func DomHelper__clinit() int64 {
	if (DomHelper__sinit != 0) {
		return 0
	}
	DomHelper__sinit = 1
	Object__clinit()
	DomHelper__sv_instance = DomHelper__new_0()
	return 0
	return 0
}
func DomHelper__initFields(this int64) int64 {
	DomHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomHelper__s_getInstance_0() int64 {
	DomHelper__clinit()
	return DomHelper__sget_instance()
	return 0
	return 0
}
func DomHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DomHelper__initFields(this)
	return 0
	return 0
}
func DomHelper__new_0() int64 {
	DomHelper__clinit()
	var this int64 = jnew(jcid_DomHelper, jsize_DomHelper)
	_ = this
	DomHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomHelper__m_createDocument_0(this int64) int64 {
	for {
		var l_factory int64 = DocumentBuilderFactory__s_newInstance_0()
		_ = l_factory
		if (jexc != 0) {
			break
		}
		var l_builder int64 = jm_newDocumentBuilder_0(l_factory)
		_ = l_builder
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_newDocument_0(l_builder)
		_ = l_document
		if (jexc != 0) {
			break
		}
		return l_document
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomHelper__m_createDocument_1__pO(this int64, p_xmlFile int64) int64 {
	var l_xmlFile int64 = p_xmlFile
	_ = l_xmlFile
	for {
		var l_factory int64 = DocumentBuilderFactory__s_newInstance_0()
		_ = l_factory
		if (jexc != 0) {
			break
		}
		var l_builder int64 = jm_newDocumentBuilder_0(l_factory)
		_ = l_builder
		if (jexc != 0) {
			break
		}
		var l_document int64 = jm_parse_1__hO(l_builder, l_xmlFile)
		_ = l_document
		if (jexc != 0) {
			break
		}
		return l_document
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func DomHelper__m_toString_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_domSource int64 = DOMSource__new_1(l_document)
		_ = l_domSource
		if (jexc != 0) {
			break
		}
		var l_byteArrayOutputStream int64 = ByteArrayOutputStream__new_0()
		_ = l_byteArrayOutputStream
		if (jexc != 0) {
			break
		}
		var l_streamResult int64 = StreamResult__new_1(l_byteArrayOutputStream)
		_ = l_streamResult
		if (jexc != 0) {
			break
		}
		var l_copyTransformerFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_copyTransformerFactory
		if (jexc != 0) {
			break
		}
		var l_copyTransformer int64 = jm_newTransformer_0(l_copyTransformerFactory)
		_ = l_copyTransformer
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_copyTransformer, l_domSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_byteArrayOutputStream)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func DomHelper__m_save_2__pOO(this int64, p_file int64, p_document int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_copyTransformerFactory int64 = TransformerFactory__s_newInstance_0()
		_ = l_copyTransformerFactory
		if (jexc != 0) {
			break
		}
		var l_copyTransformer int64 = jm_newTransformer_0(l_copyTransformerFactory)
		_ = l_copyTransformer
		if (jexc != 0) {
			break
		}
		var l_domSource int64 = DOMSource__new_1(l_document)
		_ = l_domSource
		if (jexc != 0) {
			break
		}
		jm_createNewFile_0(l_file)
		if (jexc != 0) {
			break
		}
		var l_streamResult int64 = StreamResult__new_1(l_file)
		_ = l_streamResult
		if (jexc != 0) {
			break
		}
		jm_transform_2__hOO(l_copyTransformer, l_domSource, l_streamResult)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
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
func DomHelper__m_getChildNodeList_2__pSO(this int64, p_nodeName int64, p_nodeList int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_numberOfNodes int64 = jm_getLength_0(l_nodeList)
	_ = l_numberOfNodes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70216 bool = true
		_ = jfirst_N70216
		for {
			if (!jfirst_N70216) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70216 = false
			if (!jt(jb((l_index < l_numberOfNodes)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_node), l_nodeName) == 0))) {
				return jm_getChildNodes_0(l_node)
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(l_nodeName, jr_literal(&jls_f0bc173121d6, " Node Not Found"))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomHelper__m_getChildrenWithoutTextNodes_2__pSO(this int64, p_nodeName int64, p_nodeList int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_childNodeList int64 = jm_getChildNodeList_2__hSO(this, l_nodeName, l_nodeList)
	_ = l_childNodeList
	if (jexc != 0) {
		return 0
	}
	var l_numberOfChildren int64 = jm_getLength_0(l_childNodeList)
	_ = l_numberOfChildren
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70668 bool = true
		_ = jfirst_N70668
		for {
			if (!jfirst_N70668) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70668 = false
			if (!jt(jb((l_index < l_numberOfChildren)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_childNodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getNodeType_0(l_node) != Node__sget_TEXT_NODE()))) {
				jm_add_1__hO(l_list, l_node)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_list
	return 0
	return 0
}
func DomHelper__m_getWithoutTextNodes_1__pO(this int64, p_nodeList int64) int64 {
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_list int64 = BasicArrayListD__new_0()
	_ = l_list
	if (jexc != 0) {
		return 0
	}
	var l_numberOfChildren int64 = jm_getLength_0(l_nodeList)
	_ = l_numberOfChildren
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71043 bool = true
		_ = jfirst_N71043
		for {
			if (!jfirst_N71043) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71043 = false
			if (!jt(jb((l_index < l_numberOfChildren)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getNodeType_0(l_node) != Node__sget_TEXT_NODE()))) {
				jm_add_1__hO(l_list, l_node)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_list
	return 0
	return 0
}
func DomHelper__m_searchNodeList_2__pSO(this int64, p_nodeName int64, p_nodeList int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_numberOfNodes int64 = jm_getLength_0(l_nodeList)
	_ = l_numberOfNodes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71362 bool = true
		_ = jfirst_N71362
		for {
			if (!jfirst_N71362) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71362 = false
			if (!jt(jb((l_index < l_numberOfNodes)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(DomHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_c828545c8681, "NodeName: "), jr_strOf(jm_getNodeName_0(l_node))), this, jr_literal(&jls_7549f27a8b7a, "searchNodeList"))
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_node), l_nodeName) == 0))) {
				return l_node
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(l_nodeName, jr_literal(&jls_3e072c4da449, " Node Not Found in search"))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DomHelper__m_searchNodeList_2__pSO(this int64, p_nodeName int64, p_nodeList int64) int64 {
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_numberOfNodes int64 = jm_size_0(l_nodeList)
	_ = l_numberOfNodes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71768 bool = true
		_ = jfirst_N71768
		for {
			if (!jfirst_N71768) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71768 = false
			if (!jt(jb((l_index < l_numberOfNodes)))) {
				break
			}
			var l_node int64 = jm_get_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(DomHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_c828545c8681, "NodeName: "), jr_strOf(jm_getNodeName_0(l_node))), this, jr_literal(&jls_7549f27a8b7a, "searchNodeList"))
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_node), l_nodeName) == 0))) {
				return l_node
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(l_nodeName, jr_literal(&jls_3e072c4da449, " Node Not Found in search"))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f0bc173121d6 int64 = 0
var jls_c828545c8681 int64 = 0
var jls_7549f27a8b7a int64 = 0
var jls_3e072c4da449 int64 = 0

