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
// jclass DomNodeListHelper extends Object
var DomNodeListHelper__sinit int64 = 0
func DomNodeListHelper__clinit() int64 {
	if (DomNodeListHelper__sinit != 0) {
		return 0
	}
	DomNodeListHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DomNodeListHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func DomNodeListHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return DomNodeListHelper__initFields(this)
	return 0
}
func DomNodeListHelper__new_0() int64 {
	DomNodeListHelper__clinit()
	var this int64 = jnew(jcid_DomNodeListHelper, jsize_DomNodeListHelper)
	_ = this
	DomNodeListHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DomNodeListHelper__s_getVector_1__pO(p_nodeList int64) int64 {
	DomNodeListHelper__clinit()
	var l_nodeList int64 = p_nodeList
	_ = l_nodeList
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_getLength_0(l_nodeList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N67539 bool = true
		_ = jfirst_N67539
		for {
			if (!jfirst_N67539) {
				l_index = ji((l_index + 1))
			}
			jfirst_N67539 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			jm_add_1__hS(l_vector, DomNodeHelper__s_getTextNodeValue_1__hU(jm_item_1__hI(l_nodeList, l_index)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}

