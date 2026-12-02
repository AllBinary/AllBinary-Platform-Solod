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
// jpackage org.allbinary.logic.visual.dhtml.style.css.property
// jclass CssPropertyValues extends Object implements DomNodeInterface
// jfield CssPropertyValues logUtil propertyValueVector
var CssPropertyValues__sinit int64 = 0
func CssPropertyValues__clinit() int64 {
	if (CssPropertyValues__sinit != 0) {
		return 0
	}
	CssPropertyValues__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CssPropertyValues__initFields(this int64) int64 {
	CssPropertyValues__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyValues__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyValues__initFields(this)
	CssPropertyValues__uset_propertyValueVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyValues__new_0() int64 {
	CssPropertyValues__clinit()
	var this int64 = jnew(jcid_CssPropertyValues, jsize_CssPropertyValues)
	_ = this
	CssPropertyValues__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertyValues__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CssPropertyValues__initFields(this)
	var l_indexPropertyValueHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_indexPropertyValueHashMap
	if (jexc != 0) {
		return 0
	}
	CssPropertyValues__uset_propertyValueVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_cssPropertyNodeVector int64 = DomSearchHelper__s_getAllNodes_2__hSU(jgetf_NAME(CssPropertyValueData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_cssPropertyNodeVector
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STYLE(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CssPropertyValues__uget_logUtil(this), jr_concat(jr_literal(&jls_93c1c461bd90, "Number Of Properties: "), jr_strOfLong(jm_size_0(l_cssPropertyNodeVector))), this, jr_literal(&jls_f4b5c07a7c9d, "CssProperties()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_size int64 = jm_size_0(l_cssPropertyNodeVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70629 bool = true
		_ = jfirst_N70629
		for {
			if (!jfirst_N70629) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70629 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_cssPropertyValueNode int64 = jm_get_1__hI(l_cssPropertyNodeVector, l_index)
			_ = l_cssPropertyValueNode
			if (jexc != 0) {
				break
			}
			var l_valueNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_cssPropertyValueNode))
			_ = l_valueNode
			if (jexc != 0) {
				break
			}
			var l_propertyValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_valueNode)
			_ = l_propertyValue
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_STYLE(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(CssPropertyValues__uget_logUtil(this), jr_concat(jr_literal(&jls_ec7f6035b353, "Property Value: "), l_propertyValue), this, jr_literal(&jls_f4b5c07a7c9d, "CssProperties()"))
				if (jexc != 0) {
					break
				}
			}
			var l_indexNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_INDEX(), jm_getChildNodes_0(l_cssPropertyValueNode))
			_ = l_indexNode
			if (jexc != 0) {
				break
			}
			var l_indexValue int64 = DomNodeHelper__s_getTextNodeValue_1__hO(l_indexNode)
			_ = l_indexValue
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(l_indexPropertyValueHashMap, l_indexValue, l_propertyValue)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_size2 int64 = jm_size_0(jm_keySet_0(l_indexPropertyValueHashMap))
	_ = l_size2
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71238 bool = true
		_ = jfirst_N71238
		for {
			if (!jfirst_N71238) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71238 = false
			if (!jt(jb((l_index < l_size2)))) {
				break
			}
			var l_indexInt int64 = Integer__new_1(l_index)
			_ = l_indexInt
			if (jexc != 0) {
				break
			}
			var l_propertyValue int64 = jm_get_1__hS(l_indexPropertyValueHashMap, jm_toString_0(l_indexInt))
			_ = l_propertyValue
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(CssPropertyValues__uget_propertyValueVector(this), l_propertyValue)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CssPropertyValues__new_1(p_node int64) int64 {
	CssPropertyValues__clinit()
	var this int64 = jnew(jcid_CssPropertyValues, jsize_CssPropertyValues)
	_ = this
	CssPropertyValues__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CssPropertyValues__m_toHashMap_0(this int64) int64 {
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	var l_cssPropertyValueData int64 = CssPropertyValueData__s_getInstance_0()
	_ = l_cssPropertyValueData
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(CssPropertyValues__uget_propertyValueVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71776 bool = true
		_ = jfirst_N71776
		for {
			if (!jfirst_N71776) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71776 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_value int64 = jm_get_1__hI(CssPropertyValues__uget_propertyValueVector(this), l_index)
			_ = l_value
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_NAME(l_cssPropertyValueData))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_BRACKET_OPEN(l_commonSeps))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, l_index)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_BRACKET_CLOSE(l_commonSeps))
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(l_hashMap, jm_toString_0(l_stringBuffer), l_value)
			if (jexc != 0) {
				break
			}
			l_index = ji((l_index + 1))
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func CssPropertyValues__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_hashMap int64 = jm_toHashMap_0(this)
		_ = l_hashMap
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(CssPropertyValues__uget_logUtil(this), jr_concat(jr_literal(&jls_ca6db7dacd34, "CssPropertyValues HashMap: "), jm_toString_0(l_hashMap)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"))
		if (jexc != 0) {
			return 0
		}
	}
	return ModDomHelper__s_createNameValueIndexNodes_4__hOUSO(l_document, jgetf_VALUES(CssPropertyData__s_getInstance_0()), jgetf_NAME(CssPropertyValueData__s_getInstance_0()), CssPropertyValues__uget_propertyValueVector(this))
	return 0
	return 0
}
var jls_93c1c461bd90 int64 = 0
var jls_f4b5c07a7c9d int64 = 0
var jls_ec7f6035b353 int64 = 0
var jls_ca6db7dacd34 int64 = 0
var jls_e6b273956054 int64 = 0

