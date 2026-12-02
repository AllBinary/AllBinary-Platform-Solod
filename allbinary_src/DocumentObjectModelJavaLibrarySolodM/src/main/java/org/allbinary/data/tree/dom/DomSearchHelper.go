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
// jclass DomSearchHelper extends Object
var DomSearchHelper__sinit int64 = 0
func DomSearchHelper__clinit() int64 {
	if (DomSearchHelper__sinit != 0) {
		return 0
	}
	DomSearchHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DomSearchHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func DomSearchHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DomSearchHelper__initFields(this)
	return 0
	return 0
}
func DomSearchHelper__new_0() int64 {
	DomSearchHelper__clinit()
	var this int64 = jnew(jcid_DomSearchHelper, jsize_DomSearchHelper)
	_ = this
	DomSearchHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomSearchHelper__s_getNodeNoThrow_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomSearchHelper__clinit()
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
		var jfirst_N67134 bool = true
		_ = jfirst_N67134
		for {
			if (!jfirst_N67134) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67134 = false
			if (!jt(jb((l_index < l_numberOfNodes)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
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
	return 0
	return 0
	return 0
}
func DomSearchHelper__s_getNode_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomSearchHelper__clinit()
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_node int64 = DomSearchHelper__s_getNodeNoThrow_2__hSO(l_nodeName, l_nodeList)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_node != 0))) {
		return l_node
	} else {
		jthrow(Exception__new_1(jr_concat(l_nodeName, jr_literal(&jls_3e072c4da449, " Node Not Found in search"))))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func DomSearchHelper__s_getChildNodeList_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomSearchHelper__clinit()
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_node int64 = DomSearchHelper__s_getNode_2__hSO(l_nodeName, l_nodeList)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return jm_getChildNodes_0(l_node)
	return 0
	return 0
}
func DomSearchHelper__s_getAllNodes_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomSearchHelper__clinit()
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_vector int64 = DomSearchHelper__s_getAllNodesNoThrow_2__hSO(l_nodeName, l_nodeList)
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_vector == 0))) {
		jthrow(Exception__new_1(jr_concat(l_nodeName, jr_literal(&jls_3e072c4da449, " Node Not Found in search"))))
		if (jexc != 0) {
			return 0
		}
	} else {
		return l_vector
	}
	return 0
	return 0
}
func DomSearchHelper__s_getAllNodesNoThrow_2__pSO(p_nodeName int64, p_nodeList int64) int64 {
	DomSearchHelper__clinit()
	var l_nodeName int64 = p_nodeName
	_ = l_nodeName
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_nodeVector int64 = BasicArrayListD__new_0()
	_ = l_nodeVector
	if (jexc != 0) {
		return 0
	}
	var l_numberOfNodes int64 = jm_getLength_0(l_nodeList)
	_ = l_numberOfNodes
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68120 bool = true
		_ = jfirst_N68120
		for {
			if (!jfirst_N68120) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68120 = false
			if (!jt(jb((l_index < l_numberOfNodes)))) {
				break
			}
			var l_node int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_node
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getNodeName_0(l_node), l_nodeName) == 0))) {
				jm_add_1__hO(l_nodeVector, l_node)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_nodeVector
	return 0
	return 0
}
var jls_3e072c4da449 int64 = 0

