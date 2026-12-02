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
// jclass ModDomHelper extends Object
var ModDomHelper__sinit int64 = 0
func ModDomHelper__clinit() int64 {
	if (ModDomHelper__sinit != 0) {
		return 0
	}
	ModDomHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ModDomHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func ModDomHelper__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ModDomHelper__initFields(this)
	return 0
	return 0
}
func ModDomHelper__new_0() int64 {
	ModDomHelper__clinit()
	var this int64 = jnew(jcid_ModDomHelper, jsize_ModDomHelper)
	_ = this
	ModDomHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ModDomHelper__s_createTextNode_3__pOSS(p_document int64, p_name int64, p_text int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_name int64 = p_name
	_ = l_name
	var l_text int64 = p_text
	_ = l_text
	var l_newValueNode int64 = jm_createElement_1__hS(l_document, l_name)
	_ = l_newValueNode
	if (jexc != 0) {
		return 0
	}
	var l_newValueTextNode int64 = jm_createTextNode_1__hS(l_document, l_text)
	_ = l_newValueTextNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_newValueNode, l_newValueTextNode)
	if (jexc != 0) {
		return 0
	}
	return l_newValueNode
	return 0
	return 0
}
func ModDomHelper__s_createValueNode_2__pOS(p_document int64, p_text int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_text int64 = p_text
	_ = l_text
	return ModDomHelper__s_createTextNode_3__hOSS(l_document, DomData__sget_VALUE(), l_text)
	return 0
	return 0
}
func ModDomHelper__s_createNameNode_2__pOS(p_document int64, p_text int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_text int64 = p_text
	_ = l_text
	return ModDomHelper__s_createTextNode_3__hOSS(l_document, DomData__sget_NAME(), l_text)
	return 0
	return 0
}
func ModDomHelper__s_createIndexNode_2__pOI(p_document int64, p_index int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_index int64 = p_index
	_ = l_index
	return ModDomHelper__s_createTextNode_3__hOSS(l_document, DomData__sget_INDEX(), jm_toString_0(Integer__new_1(l_index)))
	return 0
	return 0
}
func ModDomHelper__s_createNameValueNodes_4__pOSSS(p_document int64, p_elementName int64, p_nameText int64, p_valueText int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_elementName int64 = p_elementName
	_ = l_elementName
	var l_nameText int64 = p_nameText
	_ = l_nameText
	var l_valueText int64 = p_valueText
	_ = l_valueText
	var l_newNode int64 = jm_createElement_1__hS(l_document, l_elementName)
	_ = l_newNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_newNode, ModDomHelper__s_createNameNode_2__hOS(l_document, l_nameText))
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_newNode, ModDomHelper__s_createValueNode_2__hOS(l_document, l_valueText))
	if (jexc != 0) {
		return 0
	}
	return l_newNode
	return 0
	return 0
}
func ModDomHelper__s_createNameValueNodes_3__pOSS(p_document int64, p_elementNameAndNameText int64, p_valueText int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_elementNameAndNameText int64 = p_elementNameAndNameText
	_ = l_elementNameAndNameText
	var l_valueText int64 = p_valueText
	_ = l_valueText
	var l_newNode int64 = ModDomHelper__s_createNameValueNodes_4__hOSSS(l_document, l_elementNameAndNameText, l_elementNameAndNameText, l_valueText)
	_ = l_newNode
	if (jexc != 0) {
		return 0
	}
	return l_newNode
	return 0
	return 0
}
func ModDomHelper__s_createNameValueIndexNodes_4__pOSIS(p_document int64, p_elementNameAndNameText int64, p_index int64, p_valueText int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_elementNameAndNameText int64 = p_elementNameAndNameText
	_ = l_elementNameAndNameText
	var l_index int64 = p_index
	_ = l_index
	var l_valueText int64 = p_valueText
	_ = l_valueText
	var l_newNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_elementNameAndNameText, l_valueText)
	_ = l_newNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_newNode, ModDomHelper__s_createIndexNode_2__hOI(l_document, l_index))
	if (jexc != 0) {
		return 0
	}
	return l_newNode
	return 0
	return 0
}
func ModDomHelper__s_createNameValueNodes_3__pOSO(p_document int64, p_rootNode int64, p_hashMap int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_rootNode int64 = p_rootNode
	_ = l_rootNode
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_node int64 = jm_createElement_1__hS(l_document, l_rootNode)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return ModDomHelper__s_createNameValueNodes_3__hOOO(l_document, l_node, l_hashMap)
	return 0
	return 0
}
func ModDomHelper__s_createNameValueNodes_3__pOOO(p_document int64, p_node int64, p_hashMap int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = p_node
	_ = l_node
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keySet)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N69600 bool = true
		_ = jfirst_N69600
		for {
			if (!jfirst_N69600) {
				l_i = ji((l_i + 1))
			}
			jfirst_N69600 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_objectKey int64 = jr_aget(l_keyArray, l_i)
			_ = l_objectKey
			if (jexc != 0) {
				break
			}
			var l_name int64 = l_objectKey
			_ = l_name
			var l_anyType int64 = jm_get_1__hO(l_hashMap, l_objectKey)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			if jt(jb((l_anyType == 0))) {
				var l_value int64 = jgetf_EMPTY_STRING(l_stringUtil)
				_ = l_value
				jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
				if (jexc != 0) {
					break
				}
			} else if jt(jb(jisa(jclass(l_anyType), jcid_String))) {
				var l_value int64 = jm_getNonNull_1__hO(l_stringUtil, l_anyType)
				_ = l_value
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
				if (jexc != 0) {
					break
				}
			} else if jt(jb(jisa(jclass(l_anyType), jcid_HashMap))) {
				jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, l_name, l_hashMap))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_7708bb583b9a, "HashMap value is the wrong instance and is: "), ClassUtil__s_viewAll_2__hOS(l_anyType, jgetf_NEW_LINE(CommonSeps__s_getInstance_0())))))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func ModDomHelper__s_createNameValueNodes_4__pOSSO(p_document int64, p_rootNodeName int64, p_duplicateNodeName int64, p_valueVector int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_rootNodeName int64 = p_rootNodeName
	_ = l_rootNodeName
	var l_duplicateNodeName int64 = p_duplicateNodeName
	_ = l_duplicateNodeName
	var l_valueVector int64 = p_valueVector
	_ = l_valueVector
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, l_rootNodeName)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_valueVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N70579 bool = true
		_ = jfirst_N70579
		for {
			if (!jfirst_N70579) {
				l_i = ji((l_i + 1))
			}
			jfirst_N70579 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_value int64 = jm_getNonNull_1__hO(l_stringUtil, jm_get_1__hI(l_valueVector, l_i))
			_ = l_value
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_duplicateNodeName, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func ModDomHelper__s_createNameValueIndexNodes_4__pOSSO(p_document int64, p_rootNodeName int64, p_duplicateNodeName int64, p_valueVector int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_rootNodeName int64 = p_rootNodeName
	_ = l_rootNodeName
	var l_duplicateNodeName int64 = p_duplicateNodeName
	_ = l_duplicateNodeName
	var l_valueVector int64 = p_valueVector
	_ = l_valueVector
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, l_rootNodeName)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_valueVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71072 bool = true
		_ = jfirst_N71072
		for {
			if (!jfirst_N71072) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71072 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_value int64 = jm_getNonNull_1__hO(l_stringUtil, jm_get_1__hI(l_valueVector, l_index))
			_ = l_value
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueIndexNodes_4__hOSIS(l_document, l_duplicateNodeName, l_index, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func ModDomHelper__s_createNodeWithValueNodes_3__pOSO(p_document int64, p_rootNode int64, p_hashMap int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_rootNode int64 = p_rootNode
	_ = l_rootNode
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_node int64 = jm_createElement_1__hS(l_document, l_rootNode)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return ModDomHelper__s_createNodeWithValueNodes_3__hOOO(l_document, l_node, l_hashMap)
	return 0
	return 0
}
func ModDomHelper__s_createNodeWithValueNodes_3__pOOO(p_document int64, p_node int64, p_hashMap int64) int64 {
	ModDomHelper__clinit()
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = p_node
	_ = l_node
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keySet)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N71810 bool = true
		_ = jfirst_N71810
		for {
			if (!jfirst_N71810) {
				l_i = ji((l_i + 1))
			}
			jfirst_N71810 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_name int64 = jr_aget(l_keyArray, l_i)
			_ = l_name
			if (jexc != 0) {
				break
			}
			var l_anyType int64 = jm_get_1__hS(l_hashMap, l_name)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_getNonNull_1__hO(l_stringUtil, l_anyType)
			_ = l_value
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createTextNode_3__hOSS(l_document, l_name, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_7708bb583b9a int64 = 0

