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
// jpackage org.allbinary.logic.visual.transform.template.customizer.page
// jclass PageValidation extends Validation implements DomNodeInterface
// jfield PageValidation logUtil title
var PageValidation__sinit int64 = 0
func PageValidation__clinit() int64 {
	if (PageValidation__sinit != 0) {
		return 0
	}
	PageValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func PageValidation__initFields(this int64) int64 {
	PageValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidation__init_0(this int64) int64 {
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PageValidation__initFields(this)
	PageValidation__uset_title(this, TitleValidation__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidation__new_0() int64 {
	PageValidation__clinit()
	var this int64 = jnew(jcid_PageValidation, jsize_PageValidation)
	_ = this
	PageValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PageValidation__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PageValidation__initFields(this)
	var l_node int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(TitleData__s_getInstance_0()), jm_getElementsByTagName_1__hS(l_document, jgetf_NAME(PageData__s_getInstance_0())))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	PageValidation__uset_title(this, TitleValidation__new_1(l_node))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidation__new_1(p_document int64) int64 {
	PageValidation__clinit()
	var this int64 = jnew(jcid_PageValidation, jsize_PageValidation)
	_ = this
	PageValidation__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PageValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PageValidation__initFields(this)
	jm_getFormData_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidation__new_b_1(p_hashMap int64) int64 {
	PageValidation__clinit()
	var this int64 = jnew(jcid_PageValidation, jsize_PageValidation)
	_ = this
	PageValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PageValidation__m_getFormData_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	PageValidation__uset_title(this, TitleValidation__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidation__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PageValidation__uget_logUtil(this), jr_literal(&jls_c40f2aae9781, "PageValidation"), this, jgetf_IS_VALID(PageValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_booleanValue_0(jm_isValid_0(PageValidation__uget_title(this))))) {
			l_valid = 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PageValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_bb4fd8b94293, "PageValidation: "), jr_strOf(l_valid)), this, jgetf_IS_VALID(PageValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PageValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(PageValidation__uget_commonStrings(this)), l_e)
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
func PageValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_booleanValue_0(jm_isValid_0(PageValidation__uget_title(this))))) {
			jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(PageValidation__uget_title(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PageValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func PageValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PageValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func PageValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(PageData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(PageValidation__uget_title(this), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_c40f2aae9781 int64 = 0
var jls_bb4fd8b94293 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

