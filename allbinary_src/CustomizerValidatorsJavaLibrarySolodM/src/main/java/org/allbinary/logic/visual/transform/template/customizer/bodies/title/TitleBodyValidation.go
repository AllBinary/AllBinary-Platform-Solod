//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 leIIgal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.visual.transform.template.customizer.bodies.title
// jclass TitleBodyValidation extends Validation implements DomNodeInterface
// jfield TitleBodyValidation logUtil body titleValidation
var TitleBodyValidation__sinit int64 = 0
func TitleBodyValidation__clinit() int64 {
	if (TitleBodyValidation__sinit != 0) {
		return 0
	}
	TitleBodyValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func TitleBodyValidation__initFields(this int64) int64 {
	TitleBodyValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleBodyValidation__init_0(this int64) int64 {
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TitleBodyValidation__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jgetf_START(TitleBodyValidation__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TitleBodyValidation__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	TitleBodyValidation__uset_body(this, jgetf_EMPTY_STRING(l_stringUtil))
	TitleBodyValidation__uset_titleValidation(this, TitleNotRequiredValidation__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleBodyValidation__new_0() int64 {
	TitleBodyValidation__clinit()
	var this int64 = jnew(jcid_TitleBodyValidation, jsize_TitleBodyValidation)
	_ = this
	TitleBodyValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleBodyValidation__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TitleBodyValidation__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jgetf_CONSTRUCTOR(TitleBodyValidation__uget_commonStrings(this)), this, jr_literal(&jls_5f7b22907053, "Constructor(document)"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_nodeList int64 = jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(BodyData__s_getInstance_0()))
	_ = l_nodeList
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70790 bool = true
		_ = jfirst_N70790
		for {
			if (!jfirst_N70790) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70790 = false
			if (!jt(jb((l_index < jm_getLength_0(l_nodeList))))) {
				break
			}
			var l_aBodyNode int64 = jm_item_1__hI(l_nodeList, l_index)
			_ = l_aBodyNode
			if (jexc != 0) {
				break
			}
			var l_aBodyValueNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_aBodyNode))
			_ = l_aBodyValueNode
			if (jexc != 0) {
				break
			}
			TitleBodyValidation__uset_body(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_aBodyValueNode))
			if (jexc != 0) {
				break
			}
			var l_titleNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(TitleData__s_getInstance_0()), jm_getChildNodes_0(l_aBodyNode))
			_ = l_titleNode
			if (jexc != 0) {
				break
			}
			TitleBodyValidation__uset_titleValidation(this, TitleNotRequiredValidation__new_1(l_titleNode))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index > 1))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jr_literal(&jls_d73ddac89d32, "To Many Body Nodes"), this, jgetf_CONSTRUCTOR(TitleBodyValidation__uget_commonStrings(this)))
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
	return 0
	return 0
}
func TitleBodyValidation__new_1(p_document int64) int64 {
	TitleBodyValidation__clinit()
	var this int64 = jnew(jcid_TitleBodyValidation, jsize_TitleBodyValidation)
	_ = this
	TitleBodyValidation__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleBodyValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TitleBodyValidation__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jgetf_START(TitleBodyValidation__uget_commonStrings(this)), this, jr_literal(&jls_6cc33cd95ee9, "Constructor(hashmap)"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_getFormData_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleBodyValidation__new_b_1(p_hashMap int64) int64 {
	TitleBodyValidation__clinit()
	var this int64 = jnew(jcid_TitleBodyValidation, jsize_TitleBodyValidation)
	_ = this
	TitleBodyValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleBodyValidation__m_getFormData_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	TitleBodyValidation__uset_body(this, jm_get_1__hS(l_hashMap, jgetf_NAME(BodyData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	TitleBodyValidation__uset_titleValidation(this, TitleNotRequiredValidation__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleBodyValidation__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jr_literal(&jls_f7176f15798d, "TitleBodyValidation"), this, jgetf_IS_VALID(TitleBodyValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(StringValidationUtil__s_getInstance_0(), TitleBodyValidation__uget_body(this), jgetf_MIN(BodyData__s_getInstance_0()), AbSqlData__sget_MAXBLOB()))) {
			l_isValid = 0
		}
		if jt(jnot(jm_booleanValue_0(jm_isValid_0(TitleBodyValidation__uget_titleValidation(this))))) {
			l_isValid = 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_74a382fa0c04, "TitleBodyValidation: "), jr_strOf(l_isValid)), this, jgetf_IS_VALID(TitleBodyValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_isValid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TitleBodyValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(TitleBodyValidation__uget_commonStrings(this)), l_e)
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
func TitleBodyValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		{
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_47c526919fd9, "Error: Data submitted is < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, jgetf_MIN(BodyData__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f0fdec64b5f5, " or > "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXBLOB())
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
			jm_put_4__hSOSU(TitleBodyValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleBodyValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func TitleBodyValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func TitleBodyValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TitleBodyValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_0c6d23369ab8, "Title Body: "), TitleBodyValidation__uget_body(this)), this, jr_literal(&jls_ea70aa049bec, "toXmlNode(document)"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, jgetf_NAME(BodyData__s_getInstance_0()), TitleBodyValidation__uget_body(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(TitleBodyValidation__uget_titleValidation(this), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_5f7b22907053 int64 = 0
var jls_d73ddac89d32 int64 = 0
var jls_6cc33cd95ee9 int64 = 0
var jls_f7176f15798d int64 = 0
var jls_74a382fa0c04 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_47c526919fd9 int64 = 0
var jls_f0fdec64b5f5 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0
var jls_0c6d23369ab8 int64 = 0
var jls_ea70aa049bec int64 = 0

