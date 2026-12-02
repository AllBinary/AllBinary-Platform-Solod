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
// jpackage org.allbinary.data.tree.dom
// jclass DomNodeHelper extends Object
var DomNodeHelper__sinit int64 = 0
func DomNodeHelper__clinit() int64 {
	if (DomNodeHelper__sinit != 0) {
		return 0
	}
	DomNodeHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DomNodeHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func DomNodeHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DomNodeHelper__initFields(this)
	return 0
	return 0
}
func DomNodeHelper__new_0() int64 {
	DomNodeHelper__clinit()
	var this int64 = jnew(jcid_DomNodeHelper, jsize_DomNodeHelper)
	_ = this
	DomNodeHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomNodeHelper__s_getFirstChildElement_1__pO(p_parentNode int64) int64 {
	DomNodeHelper__clinit()
	var l_parentNode int64 = p_parentNode
	_ = l_parentNode
	var l_node int64 = jm_getFirstChild_0(l_parentNode)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jb((l_node != 0))) && jt(jb((jm_getNodeType_0(l_node) != Node__sget_ELEMENT_NODE())))))) {
		var l_nodeList int64 = jm_getChildNodes_0(l_parentNode)
		_ = l_nodeList
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N67243 bool = true
			_ = jfirst_N67243
			for {
				if (!jfirst_N67243) {
					l_index = ji((l_index + 1))
				}
				jfirst_N67243 = false
				if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
					break
				}
				l_node = jm_item_1__hI(l_nodeList, l_index)
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_getNodeType_0(l_node) == 1))) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return l_node
	return 0
	return 0
}
func DomNodeHelper__s_getTextNodeValue_1__pO(p_node int64) int64 {
	DomNodeHelper__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_nodeTextNode int64 = jm_getFirstChild_0(l_node)
	_ = l_nodeTextNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_nodeTextNode != 0))) {
		return jm_getNodeValue_0(l_nodeTextNode)
	} else {
		return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	}
	return 0
	return 0
}
func DomNodeHelper__s_getTextNodeValue_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomNodeHelper__clinit()
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_node int64 = DomSearchHelper__s_getNode_2__hSO(l_nodeName, l_nodeList)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return DomNodeHelper__s_getTextNodeValue_1__hO(l_node)
	return 0
	return 0
}
func DomNodeHelper__s_getTextNodesValue_1__pO(p_node int64) int64 {
	DomNodeHelper__clinit()
	var l_node int64 = p_node
	_ = l_node
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_nodeList int64 = jm_getChildNodes_0(l_node)
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67917 bool = true
		_ = jfirst_N67917
		for {
			if (!jfirst_N67917) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67917 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_nodeTextNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_nodeTextNode
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_getNodeType_0(l_nodeTextNode) == Node__sget_TEXT_NODE()))) {
				if jt(jb((l_nodeTextNode != 0))) {
					jm_append_1__hU(l_stringBuffer, jm_getNodeValue_0(l_nodeTextNode))
					if (jexc != 0) {
						break
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}

