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
// jpackage org.allbinary.logic.communication.http.request
// jclass NameSpaceRequestParams extends RequestParams
// jfield NameSpaceRequestParams logUtil
var NameSpaceRequestParams__sinit int64 = 0
func NameSpaceRequestParams__clinit() int64 {
	if (NameSpaceRequestParams__sinit != 0) {
		return 0
	}
	NameSpaceRequestParams__sinit = 1
	RequestParams__clinit()
	return 0
	return 0
}
func NameSpaceRequestParams__initFields(this int64) int64 {
	NameSpaceRequestParams__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NameSpaceRequestParams__init_0(this int64) int64 {
	RequestParams__init_0(this)
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParams__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_d29a9beeb712, "Constructing empty"), this, jgetf_CONSTRUCTOR(NameSpaceRequestParams__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func NameSpaceRequestParams__new_0() int64 {
	NameSpaceRequestParams__clinit()
	var this int64 = jnew(jcid_NameSpaceRequestParams, jsize_NameSpaceRequestParams)
	_ = this
	NameSpaceRequestParams__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NameSpaceRequestParams__init_1(this int64, p_httpServletRequest int64) int64 {
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	RequestParams__init_1(this, l_httpServletRequest)
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParams__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_d6db7152d075, "Constructing from HttpServletRequest"), this, jgetf_CONSTRUCTOR(NameSpaceRequestParams__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func NameSpaceRequestParams__new_1(p_httpServletRequest int64) int64 {
	NameSpaceRequestParams__clinit()
	var this int64 = jnew(jcid_NameSpaceRequestParams, jsize_NameSpaceRequestParams)
	_ = this
	NameSpaceRequestParams__init_1(this, p_httpServletRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NameSpaceRequestParams__init_b_1(this int64, p_pageContext int64) int64 {
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	RequestParams__init_1(this, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	NameSpaceRequestParams__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_81823aa4eea0, "Constructing from PageContext"), this, jgetf_CONSTRUCTOR(NameSpaceRequestParams__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func NameSpaceRequestParams__new_b_1(p_pageContext int64) int64 {
	NameSpaceRequestParams__clinit()
	var this int64 = jnew(jcid_NameSpaceRequestParams, jsize_NameSpaceRequestParams)
	_ = this
	NameSpaceRequestParams__init_b_1(this, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NameSpaceRequestParams__m_createPackageNode_3__pOSO(this int64, p_document int64, p_packageName int64, p_packagePropertiesHashMap int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_packageName int64 = p_packageName
	_ = l_packageName
	var l_packagePropertiesHashMap int64 = p_packagePropertiesHashMap
	_ = l_packagePropertiesHashMap
	var l_node int64 = jm_createElement_1__hS(l_document, l_packageName)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_propertyKeySet int64 = jm_keySet_0(l_packagePropertiesHashMap)
	_ = l_propertyKeySet
	if (jexc != 0) {
		return 0
	}
	var l_propertyKeySetArray int64 = jm_toArray_0(l_propertyKeySet)
	_ = l_propertyKeySetArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_propertyKeySetArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71676 bool = true
		_ = jfirst_N71676
		for {
			if (!jfirst_N71676) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71676 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_propertyName int64 = jr_aget(l_propertyKeySetArray, l_index)
			_ = l_propertyName
			if (jexc != 0) {
				break
			}
			var l_propertyValue int64 = jm_get_1__hS(l_packagePropertiesHashMap, l_propertyName)
			_ = l_propertyValue
			if (jexc != 0) {
				break
			}
			var l_propertyNode int64 = ModDomHelper__s_createTextNode_3__hOSS(l_document, l_propertyName, l_propertyValue)
			_ = l_propertyNode
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_node, l_propertyNode)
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
func NameSpaceRequestParams__m_createPackageMultiNode_4__pOOSO(this int64, p_document int64, p_nameSpaceRequestParam int64, p_packageName int64, p_packagePropertiesHashMap int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_nameSpaceRequestParam int64 = p_nameSpaceRequestParam
	_ = l_nameSpaceRequestParam
	var l_packageName int64 = p_packageName
	_ = l_packageName
	var l_packagePropertiesHashMap int64 = p_packagePropertiesHashMap
	_ = l_packagePropertiesHashMap
	var l_beginIndex int64 = String__m_indexOfChar_1(l_packageName, 91)
	_ = l_beginIndex
	if (jexc != 0) {
		return 0
	}
	var l_indexValue int64 = jm_substring_2__hII(l_packageName, ji((l_beginIndex + 1)), ji((jm_length_0(l_packageName) - 1)))
	_ = l_indexValue
	if (jexc != 0) {
		return 0
	}
	var l_multiElementPackage int64 = jm_substring_2__hII(l_packageName, 0, l_beginIndex)
	_ = l_multiElementPackage
	if (jexc != 0) {
		return 0
	}
	var l_selectedValue int64 = jm_getValue_0(l_nameSpaceRequestParam)
	_ = l_selectedValue
	if (jexc != 0) {
		return 0
	}
	var l_propertyValue int64 = jm_get_1__hS(l_packagePropertiesHashMap, DomData__sget_VALUE())
	_ = l_propertyValue
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_compareTo_1__hS(l_propertyValue, NameSpaceRequestParamData__sget_VALUE()) != 0))) {
		l_selectedValue = l_propertyValue
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_d70c205fb1d9, "\x0aAppending Multinode Element: "), l_multiElementPackage), jr_literal(&jls_3997668c1241, "[")), l_indexValue), jr_literal(&jls_2dbe23949ed6, "] ")), l_selectedValue), this, jr_literal(&jls_2d1a24c7574e, "createPackageMultiNode"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_nextNode int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_multiElementPackage, l_selectedValue)
	_ = l_nextNode
	if (jexc != 0) {
		return 0
	}
	var l_indexNode int64 = ModDomHelper__s_createTextNode_3__hOSS(l_document, DomData__sget_INDEX(), l_indexValue)
	_ = l_indexNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(l_nextNode, l_indexNode)
	if (jexc != 0) {
		return 0
	}
	return l_nextNode
	return 0
	return 0
}
func NameSpaceRequestParams__m_getRootNode_3__pSOO(this int64, p_rootElementPackage int64, p_packagePropertiesHashMap int64, p_document int64) int64 {
	var l_rootElementPackage int64 = p_rootElementPackage
	_ = l_rootElementPackage
	var l_packagePropertiesHashMap int64 = p_packagePropertiesHashMap
	_ = l_packagePropertiesHashMap
	var l_document int64 = p_document
	_ = l_document
	var l_rootNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(l_rootElementPackage, jm_getChildNodes_0(l_document))
	_ = l_rootNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_rootNode == 0))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_3cbd9a78fdbc, "\x0aAppending Document Root: "), jr_literal(&jls_acde689dd782, "\x0aElementName: ")), l_rootElementPackage), jr_literal(&jls_7b63b0798821, "\x0aProperties: ")), jm_toString_0(l_packagePropertiesHashMap)), this, jr_literal(&jls_5370ff2cebca, "getRootNode"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_node int64 = jm_createPackageNode_3__hOSO(this, l_document, l_rootElementPackage, l_packagePropertiesHashMap)
		_ = l_node
		if (jexc != 0) {
			return 0
		}
		jm_appendChild_1__hO(l_document, l_node)
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_697462f12a3e, "\x0aAppended Document Created: "), XmlDocumentHelper__s_toString_1__hO(l_document)), this, jr_literal(&jls_5370ff2cebca, "getRootNode"))
			if (jexc != 0) {
				return 0
			}
		}
		return l_node
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_17987f6e11c0, "\x0aUsing Existing Root Node"), this, jr_literal(&jls_5370ff2cebca, "getRootNode"))
			if (jexc != 0) {
				return 0
			}
		}
		return l_rootNode
	}
	return 0
	return 0
}
func NameSpaceRequestParams__m_addNewProperties_3__pOOO(this int64, p_document int64, p_node int64, p_nextPackagePropertiesHashMap int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = p_node
	_ = l_node
	var l_nextPackagePropertiesHashMap int64 = p_nextPackagePropertiesHashMap
	_ = l_nextPackagePropertiesHashMap
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jm_toString_0(jm_append_1__hU(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_35aa4aa299ea, "\x0aAdding Any New Properties: ")), jm_toString_0(l_nextPackagePropertiesHashMap)), jr_literal(&jls_98998b43f3c0, "\x0ato node: ")), jm_getNodeName_0(l_node))), this, jr_literal(&jls_a6633f4d3556, "addNewProperties"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_propertyNameSet int64 = jm_keySet_0(l_nextPackagePropertiesHashMap)
	_ = l_propertyNameSet
	if (jexc != 0) {
		return 0
	}
	var l_propertyNameSetArray int64 = jm_toArray_0(l_propertyNameSet)
	_ = l_propertyNameSetArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_propertyNameSetArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73997 bool = true
		_ = jfirst_N73997
		for {
			if (!jfirst_N73997) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73997 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextPropertyName int64 = jr_aget(l_propertyNameSetArray, l_index)
			_ = l_nextPropertyName
			if (jexc != 0) {
				break
			}
			var l_propertyValue int64 = jm_getNonNull_1__hO(StringUtil__s_getInstance_0(), jm_get_1__hS(l_nextPackagePropertiesHashMap, l_nextPropertyName))
			_ = l_propertyValue
			if (jexc != 0) {
				break
			}
			var l_valueNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(l_nextPropertyName, jm_getChildNodes_0(l_node))
			_ = l_valueNode
			if (jexc != 0) {
				break
			}
			if jt(jb((l_valueNode != 0))) {
				var l_existingElementNodeTextNodeValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_valueNode)
				_ = l_existingElementNodeTextNodeValue
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_7731858d9405, "\x0aIf property: \""), l_nextPropertyName), jr_literal(&jls_e72328714ac5, " is the same as:\x0a")), jr_literal(&jls_f25c2ea7717f, "Node: ")), jr_strOf(jm_getNodeName_0(l_node))), jr_literal(&jls_491fed0c784b, " then: ")), l_propertyValue), jr_literal(&jls_f50558ccd0d1, "==")), l_existingElementNodeTextNodeValue), this, jr_literal(&jls_a6633f4d3556, "addNewProperties"))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_compareTo_1__hS(l_propertyValue, l_existingElementNodeTextNodeValue) != 0))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_17779d87ae19, "At least one Property from NameSpaceRequest Package was different from Node"), this, jr_literal(&jls_a6633f4d3556, "addNewProperties"))
						if (jexc != 0) {
							break
						}
					}
					jthrow(Exception__new_1(jr_literal(&jls_61e15131d39d, "Property Modifications Should Not Occur")))
					if (jexc != 0) {
						break
					}
				}
			} else {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_09016402dd0a, "Adding a new Property: "), l_nextPropertyName), jr_literal(&jls_5092420e388b, "=")), l_propertyValue), this, jr_literal(&jls_a6633f4d3556, "addNewProperties"))
					if (jexc != 0) {
						break
					}
				}
				var l_newPropertyNode int64 = ModDomHelper__s_createTextNode_3__hOSS(l_document, l_nextPropertyName, l_propertyValue)
				_ = l_newPropertyNode
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hO(l_node, l_newPropertyNode)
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
func NameSpaceRequestParams__m_isElementValueTextNodeEqual_2__pOO(this int64, p_nextPackagePropertiesHashMap int64, p_node int64) int64 {
	var l_nextPackagePropertiesHashMap int64 = p_nextPackagePropertiesHashMap
	_ = l_nextPackagePropertiesHashMap
	var l_node int64 = p_node
	_ = l_node
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_4dcb2be4eae2, "\x0aComparing the value property in: "), jm_toString_0(l_nextPackagePropertiesHashMap)), jr_literal(&jls_69f721bea939, "\x0ato node child leaves of node: ")), jr_strOf(jm_getNodeName_0(l_node))), this, jr_literal(&jls_697a30854749, "isElementValueTextNodeEqual"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_propertyValue int64 = jm_get_1__hS(l_nextPackagePropertiesHashMap, DomData__sget_VALUE())
	_ = l_propertyValue
	if (jexc != 0) {
		return 0
	}
	var l_valueNode int64 = DomSearchHelper__s_getNodeNoThrow_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_node))
	_ = l_valueNode
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_valueNode != 0))) {
		var l_existingElementNodeTextNodeValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_valueNode)
		_ = l_existingElementNodeTextNodeValue
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jm_compareTo_1__hS(l_propertyValue, l_existingElementNodeTextNodeValue) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_b6b49701d23c, "Value Node is the same"), this, jr_literal(&jls_697a30854749, "isElementValueTextNodeEqual"))
				if (jexc != 0) {
					return 0
				}
			}
			return 1
		}
	} else {
		return 1
	}
	return 0
	return 0
	return 0
}
func NameSpaceRequestParams__m_isElementValueTextNodeUnique_2__pOO(this int64, p_nextPackagePropertiesHashMap int64, p_elementNodeVector int64) int64 {
	var l_nextPackagePropertiesHashMap int64 = p_nextPackagePropertiesHashMap
	_ = l_nextPackagePropertiesHashMap
	var l_elementNodeVector int64 = p_elementNodeVector
	_ = l_elementNodeVector
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_de8b1801cecd, "\x0aComparing Properties of: "), jr_strOfLong(jm_size_0(l_elementNodeVector))), jr_literal(&jls_e25debaf34ff, " Nodes")), this, jr_literal(&jls_9f8848dab654, "isElementValueTextNodeUnique"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_size int64 = jm_size_0(l_elementNodeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75924 bool = true
		_ = jfirst_N75924
		for {
			if (!jfirst_N75924) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75924 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_existingElementNode int64 = jm_get_1__hI(l_elementNodeVector, l_index)
			_ = l_existingElementNode
			if (jexc != 0) {
				break
			}
			if jt(jm_isElementValueTextNodeEqual_2__hOO(this, l_nextPackagePropertiesHashMap, l_existingElementNode)) {
				return l_index
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return ((-1))
	return 0
	return 0
}
func NameSpaceRequestParams__m_addChildren_3__pOOO(this int64, p_document int64, p_rootNode int64, p_nameSpaceRequestParam int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_rootNode int64 = p_rootNode
	_ = l_rootNode
	var l_nameSpaceRequestParam int64 = p_nameSpaceRequestParam
	_ = l_nameSpaceRequestParam
	var l_node int64 = l_rootNode
	_ = l_node
	var l_packageVector int64 = jm_getPackages_0(l_nameSpaceRequestParam)
	_ = l_packageVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_packageVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N76343 bool = true
		_ = jfirst_N76343
		for {
			if (!jfirst_N76343) {
				l_index = ji((l_index + 1))
			}
			jfirst_N76343 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextPackageName int64 = jm_get_1__hI(l_packageVector, l_index)
			_ = l_nextPackageName
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hU(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_7c456bca5307, "\x0aTrying to Add Child to Node: ")), jm_getNodeName_0(l_node)), jr_literal(&jls_78e75b946d18, "\x0awith new PackageName: ")), l_nextPackageName)), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
				if (jexc != 0) {
					break
				}
			}
			var l_nextPackagePropertiesHashMap int64 = jm_getPackageProperties_1__hI(l_nameSpaceRequestParam, l_index)
			_ = l_nextPackagePropertiesHashMap
			if (jexc != 0) {
				break
			}
			var l_elementNodeVector int64 = DomSearchHelper__s_getAllNodesNoThrow_2__hSU(l_nextPackageName, jm_getChildNodes_0(l_node))
			_ = l_elementNodeVector
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_literal(&jls_e8c6bc8f4ab3, "\x0aDocument Contains "), jr_strOfLong(jm_size_0(l_elementNodeVector))), jr_literal(&jls_8f81dafb0311, " Node(s) With Same Name")), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
				if (jexc != 0) {
					break
				}
			}
			var l_isElementValueTextNodeUniqueIndex int64 = jm_isElementValueTextNodeUnique_2__hOO(this, l_nextPackagePropertiesHashMap, l_elementNodeVector)
			_ = l_isElementValueTextNodeUniqueIndex
			if (jexc != 0) {
				break
			}
			if jt(jb((jt((jb((jt(jb((jm_size_0(l_elementNodeVector) == 0))) || jt(jb((l_isElementValueTextNodeUniqueIndex == ((-1))))))))) && jt(jnot(jm_endsWith_1__hS(l_nextPackageName, jgetf_BRACKET_CLOSE(CommonSeps__s_getInstance_0()))))))) {
				var l_nextNode int64 = jm_createPackageNode_3__hOSO(this, l_document, l_nextPackageName, l_nextPackagePropertiesHashMap)
				_ = l_nextNode
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hO(l_node, l_nextNode)
				if (jexc != 0) {
					break
				}
				l_node = l_nextNode
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_0d494f26b767, "\x0aAppended Package: "), jr_strOf(jm_getNodeName_0(l_node))), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_697462f12a3e, "\x0aAppended Document Created: "), XmlDocumentHelper__s_toString_1__hO(l_document)), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
					if (jexc != 0) {
						break
					}
				}
			} else if jt(jm_endsWith_1__hS(l_nextPackageName, jgetf_BRACKET_CLOSE(CommonSeps__s_getInstance_0()))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_16df49ea93db, "Package is MultiNode: just append"), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
					if (jexc != 0) {
						break
					}
				}
				var l_nextNode int64 = jm_createPackageMultiNode_4__hOOSO(this, l_document, l_nameSpaceRequestParam, l_nextPackageName, l_nextPackagePropertiesHashMap)
				_ = l_nextNode
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hO(l_node, l_nextNode)
				if (jexc != 0) {
					break
				}
				l_node = l_nextNode
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_78f17dc6569d, "\x0aAppended Multinode Element: "), XmlDocumentHelper__s_toString_1__hO(l_document)), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
					if (jexc != 0) {
						break
					}
				}
			} else {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_502cb798c680, "Value Node already exists: Now compare (properties to leaf nodes)"), this, jr_literal(&jls_d00e18862dd3, "addChildren"))
					if (jexc != 0) {
						break
					}
				}
				var l_nodeNameDuplicateNode int64 = jm_get_1__hI(l_elementNodeVector, l_isElementValueTextNodeUniqueIndex)
				_ = l_nodeNameDuplicateNode
				if (jexc != 0) {
					break
				}
				l_node = jm_addNewProperties_3__hOOO(this, l_document, l_nodeNameDuplicateNode, l_nextPackagePropertiesHashMap)
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_literal(&jls_2ac15e8fbc39, "\x0aDuplicate Node Found: Moving to next child ^"), this, jr_literal(&jls_6a9dc54e36ac, "addChildre"))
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
	return l_document
	return 0
	return 0
}
func NameSpaceRequestParams__m_addNameSpace_3__pSSO(this int64, p_key int64, p_value int64, p_document int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	var l_document int64 = p_document
	_ = l_document
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_f6859eb17162, "NameSpace key: ")), l_key), jr_literal(&jls_7f095bf18c67, " Value: ")), l_value)), this, jr_literal(&jls_9fd44017ca71, "addNameSpace"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_nameSpaceRequestParam int64 = NameSpaceRequestParam__new_2(l_key, l_value)
	_ = l_nameSpaceRequestParam
	if (jexc != 0) {
		return 0
	}
	var l_packageVector int64 = jm_getPackages_0(l_nameSpaceRequestParam)
	_ = l_packageVector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_packageVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N78624 bool = true
		_ = jfirst_N78624
		for {
			if (!jfirst_N78624) {
				l_index = ji((l_index + 1))
			}
			jfirst_N78624 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_packageName int64 = jm_get_1__hI(l_packageVector, l_index)
			_ = l_packageName
			if (jexc != 0) {
				break
			}
			var l_packagePropertiesHashMap int64 = jm_getPackageProperties_1__hI(l_nameSpaceRequestParam, jm_indexOf_1__hS(l_packageVector, l_packageName))
			_ = l_packagePropertiesHashMap
			if (jexc != 0) {
				break
			}
			var l_rootNode int64 = jm_getRootNode_3__hSOO(this, l_packageName, l_packagePropertiesHashMap, l_document)
			_ = l_rootNode
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index < ji((l_size - 1))))) {
				return jm_addChildren_3__hOOO(this, l_document, l_rootNode, l_nameSpaceRequestParam)
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_document
	return 0
	return 0
}
func NameSpaceRequestParams__m_toHashMap_0(this int64) int64 {
	var l_document int64 = DomDocumentHelper__s_create_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_keys int64 = jm_keySet_0(jm_getMap_0(this))
	_ = l_keys
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keys)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_keySize int64 = jr_alen(l_keyArray)
	_ = l_keySize
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_4fc091ab4bde, "NameSpace Request Size: "), jr_strOfLong(jm_size_0(l_keys))), this, jr_literal(&jls_1a5f554f9833, "toHashMap"))
		if (jexc != 0) {
			return 0
		}
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N79483 bool = true
		_ = jfirst_N79483
		for {
			if (!jfirst_N79483) {
				l_i = ji((l_i + 1))
			}
			jfirst_N79483 = false
			if (!jt(jb((l_i < l_keySize)))) {
				break
			}
			var l_key int64 = jr_aget(l_keyArray, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_anyType int64 = jm_get_1__hS(jm_getMap_0(this), l_key)
			_ = l_anyType
			if (jexc != 0) {
				break
			}
			var l_className int64 = jr_classNameOf(l_anyType)
			_ = l_className
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_ae3c9b5b74dd, "Request Param Class: "), l_className), this, jr_literal(&jls_1a5f554f9833, "toHashMap"))
				if (jexc != 0) {
					break
				}
			}
			if jt(jb(jisa(jclass(jm_get_1__hS(jm_getMap_0(this), l_key)), jcid_String))) {
				var l_value int64 = jm_get_1__hS(jm_getMap_0(this), l_key)
				_ = l_value
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_indexOf_1__hS(l_key, NameSpaceRequestParamData__sget_NAME()) < 0))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_b50e084ffcfc, "Not NameSpace key: "), l_key), jr_literal(&jls_7f095bf18c67, " Value: ")), l_value), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
						if (jexc != 0) {
							break
						}
					}
					jm_put_2__hOO(l_hashMap, jr_newString1(l_key), jr_newString1(l_value))
					if (jexc != 0) {
						break
					}
				} else {
					l_document = jm_addNameSpace_3__hOOO(this, jr_newString1(l_key), jr_newString1(l_value), l_document)
					if (jexc != 0) {
						break
					}
				}
			} else if jt(jb(jisa(jclass(jm_get_1__hS(jm_getMap_0(this), l_key)), jcid_))) {
				var l_values int64 = jm_get_1__hS(jm_getMap_0(this), l_key)
				_ = l_values
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_indexOf_1__hS(l_key, NameSpaceRequestParamData__sget_NAME()) < 0))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_b50e084ffcfc, "Not NameSpace key: "), l_key), jr_literal(&jls_7f095bf18c67, " Value: ")), jr_aget(l_values, 0)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
						if (jexc != 0) {
							break
						}
					}
					jm_put_2__hOO(l_hashMap, jr_newString1(l_key), jr_newString1(jr_aget(l_values, 0)))
					if (jexc != 0) {
						break
					}
				} else {
					l_document = jm_addNameSpace_3__hOOO(this, jr_newString1(l_key), jr_newString1(jr_aget(l_values, 0)), l_document)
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
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NameSpaceRequestParams__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_3756e6fafed9, "NameSpaceRequestParams: "), jm_toString_0(jm_getMap_0(this))), jr_literal(&jls_90b360f08d32, "\x0atoHashMap(): ")), jm_toString_0(l_hashMap)), jr_literal(&jls_c6312267f554, "\x0aDocument Created: ")), XmlDocumentHelper__s_toString_1__hO(l_document)), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_put_2__hSO(l_hashMap, NameSpaceRequestParamData__sget_DOCUMENT(), l_document)
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
var jls_d29a9beeb712 int64 = 0
var jls_d6db7152d075 int64 = 0
var jls_81823aa4eea0 int64 = 0
var jls_d70c205fb1d9 int64 = 0
var jls_3997668c1241 int64 = 0
var jls_2dbe23949ed6 int64 = 0
var jls_2d1a24c7574e int64 = 0
var jls_3cbd9a78fdbc int64 = 0
var jls_acde689dd782 int64 = 0
var jls_7b63b0798821 int64 = 0
var jls_5370ff2cebca int64 = 0
var jls_697462f12a3e int64 = 0
var jls_17987f6e11c0 int64 = 0
var jls_35aa4aa299ea int64 = 0
var jls_98998b43f3c0 int64 = 0
var jls_a6633f4d3556 int64 = 0
var jls_7731858d9405 int64 = 0
var jls_e72328714ac5 int64 = 0
var jls_f25c2ea7717f int64 = 0
var jls_491fed0c784b int64 = 0
var jls_f50558ccd0d1 int64 = 0
var jls_17779d87ae19 int64 = 0
var jls_61e15131d39d int64 = 0
var jls_09016402dd0a int64 = 0
var jls_5092420e388b int64 = 0
var jls_4dcb2be4eae2 int64 = 0
var jls_69f721bea939 int64 = 0
var jls_697a30854749 int64 = 0
var jls_b6b49701d23c int64 = 0
var jls_de8b1801cecd int64 = 0
var jls_e25debaf34ff int64 = 0
var jls_9f8848dab654 int64 = 0
var jls_7c456bca5307 int64 = 0
var jls_78e75b946d18 int64 = 0
var jls_d00e18862dd3 int64 = 0
var jls_e8c6bc8f4ab3 int64 = 0
var jls_8f81dafb0311 int64 = 0
var jls_0d494f26b767 int64 = 0
var jls_16df49ea93db int64 = 0
var jls_78f17dc6569d int64 = 0
var jls_502cb798c680 int64 = 0
var jls_2ac15e8fbc39 int64 = 0
var jls_6a9dc54e36ac int64 = 0
var jls_f6859eb17162 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_9fd44017ca71 int64 = 0
var jls_4fc091ab4bde int64 = 0
var jls_1a5f554f9833 int64 = 0
var jls_ae3c9b5b74dd int64 = 0
var jls_b50e084ffcfc int64 = 0
var jls_07ac7199ab67 int64 = 0
var jls_3756e6fafed9 int64 = 0
var jls_90b360f08d32 int64 = 0
var jls_c6312267f554 int64 = 0

