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
// jpackage org.allbinary.logic.control.workflow.request
// jclass BasicWorkFlow extends Object
// jfield BasicWorkFlow logUtil commonStrings workFlowDoc workFlowName storeName
var BasicWorkFlow__sinit int64 = 0
func BasicWorkFlow__clinit() int64 {
	if (BasicWorkFlow__sinit != 0) {
		return 0
	}
	BasicWorkFlow__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicWorkFlow__initFields(this int64) int64 {
	BasicWorkFlow__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicWorkFlow__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__initFields(this)
	BasicWorkFlow__uset_workFlowName(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_workFlowDoc(this, DomDocumentHelper__s_create_0())
	if (jexc != 0) {
		return 0
	}
	var l_workFlowNode int64 = jm_createElement_1__hU(BasicWorkFlow__uget_workFlowDoc(this), jgetf_WORKFLOW(WorkFlowData__s_getInstance_0()))
	_ = l_workFlowNode
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(BasicWorkFlow__uget_workFlowDoc(this), l_workFlowNode)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicWorkFlow__new_0() int64 {
	BasicWorkFlow__clinit()
	var this int64 = jnew(jcid_BasicWorkFlow, jsize_BasicWorkFlow)
	_ = this
	BasicWorkFlow__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicWorkFlow__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__initFields(this)
	var l_weblisketSession int64 = WeblisketSession__new_2(l_hashMap, l_pageContext)
	_ = l_weblisketSession
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_storeName(this, jm_getStoreName_0(l_weblisketSession))
	if (jexc != 0) {
		return 0
	}
	var l_requestHashMap int64 = jm_toHashMap_0(RequestParams__new_1(l_pageContext))
	_ = l_requestHashMap
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_workFlowName(this, jm_get_1__hS(l_requestHashMap, jgetf_NAME(WorkFlowData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_workFlowDoc(this, DomDocumentHelper__s_create_1__hO(jm_get_1__hS(l_requestHashMap, jgetf_DATA(WorkFlowData__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicWorkFlow__new_2(p_hashMap int64, p_pageContext int64) int64 {
	BasicWorkFlow__clinit()
	var this int64 = jnew(jcid_BasicWorkFlow, jsize_BasicWorkFlow)
	_ = this
	BasicWorkFlow__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicWorkFlow__init_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__initFields(this)
	BasicWorkFlow__uset_workFlowName(this, jm_get_1__hS(l_hashMap, jgetf_NAME(WorkFlowData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_storeName(this, jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	BasicWorkFlow__uset_workFlowDoc(this, DomDocumentHelper__s_create_1__hO(jm_get_1__hS(l_hashMap, jgetf_DATA(WorkFlowData__s_getInstance_0()))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicWorkFlow__new_1(p_hashMap int64) int64 {
	BasicWorkFlow__clinit()
	var this int64 = jnew(jcid_BasicWorkFlow, jsize_BasicWorkFlow)
	_ = this
	BasicWorkFlow__init_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicWorkFlow__m_getName_0(this int64) int64 {
	return BasicWorkFlow__uget_workFlowName(this)
	return 0
	return 0
}
func BasicWorkFlow__m_getStoreName_0(this int64) int64 {
	return BasicWorkFlow__uget_storeName(this)
	return 0
	return 0
}
func BasicWorkFlow__m_getKey_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func BasicWorkFlow__m_toVector_0(this int64) int64 {
	var l_values int64 = BasicArrayListD__new_0()
	_ = l_values
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_values, BasicWorkFlow__uget_workFlowName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_values, BasicWorkFlow__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_values, XmlDocumentHelper__s_toString_1__hO(BasicWorkFlow__uget_workFlowDoc(this)))
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
	_ = l_time
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_values, l_time)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_values, l_time)
	if (jexc != 0) {
		return 0
	}
	return l_values
	return 0
	return 0
}
func BasicWorkFlow__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(WorkFlowData__s_getInstance_0()), BasicWorkFlow__uget_workFlowName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()), BasicWorkFlow__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_DATA(WorkFlowData__s_getInstance_0()), XmlDocumentHelper__s_toString_1__hO(BasicWorkFlow__uget_workFlowDoc(this)))
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
	_ = l_time
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()), l_time)
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func BasicWorkFlow__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_hashMap int64 = jm_toHashMap_0(this)
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		var l_keySet int64 = jm_keySet_0(l_hashMap)
		_ = l_keySet
		if (jexc != 0) {
			break
		}
		var l_node int64 = jm_createElement_1__hU(l_document, jgetf_WORKFLOW(WorkFlowData__s_getInstance_0()))
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_nameArray int64 = jm_toArray_0(l_keySet)
		_ = l_nameArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_nameArray)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N74795 bool = true
			_ = jfirst_N74795
			for {
				if (!jfirst_N74795) {
					l_index = ji((l_index + 1))
				}
				jfirst_N74795 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_name int64 = jr_aget(l_nameArray, l_index)
				_ = l_name
				if (jexc != 0) {
					break
				}
				var l_value int64 = jm_get_1__hS(l_hashMap, l_name)
				_ = l_value
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicWorkFlow__uget_logUtil(this), jgetf_EXCEPTION(BasicWorkFlow__uget_commonStrings(this)), this, jr_literal(&jls_e6b273956054, "toXmlNode()"), l_e)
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
func BasicWorkFlow__m_toXmlDoc_0(this int64) int64 {
	for {
		return BasicWorkFlow__uget_workFlowDoc(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicWorkFlow__uget_logUtil(this), jgetf_EXCEPTION(BasicWorkFlow__uget_commonStrings(this)), this, jr_literal(&jls_0c781fe57f11, "toXmlDoc()"), l_e)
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
func BasicWorkFlow__m_isValid_0(this int64) int64 {
	for {
		var l_returnBoolean int64 = 1
		_ = l_returnBoolean
		if jt(jb((BasicWorkFlow__uget_workFlowName(this) == 0))) {
			l_returnBoolean = 0
		}
		return l_returnBoolean
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicWorkFlow__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(BasicWorkFlow__uget_commonStrings(this)), l_e)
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
func BasicWorkFlow__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((BasicWorkFlow__uget_workFlowName(this) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_265617eecadd, "No WorkFlow name specified."))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicWorkFlow__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicWorkFlow__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func BasicWorkFlow__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_e6b273956054 int64 = 0
var jls_0c781fe57f11 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_265617eecadd int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

