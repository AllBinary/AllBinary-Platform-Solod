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
// * III
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.visual.transform.template.customizer.includes.meta
// jclass MetaValidation extends Validation implements DomNodeInterface
// jfield MetaValidation logUtil label name httpEquiv content
var MetaValidation__sinit int64 = 0
func MetaValidation__clinit() int64 {
	if (MetaValidation__sinit != 0) {
		return 0
	}
	MetaValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func MetaValidation__initFields(this int64) int64 {
	MetaValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MetaValidation__init_4(this int64, p_htmlMetaAttributeData int64, p_label int64, p_attributeValue int64, p_contentValue int64) int64 {
	var l_htmlMetaAttributeData int64 = p_htmlMetaAttributeData
	_ = l_htmlMetaAttributeData
	var l_label int64 = p_label
	_ = l_label
	var l_attributeValue int64 = p_attributeValue
	_ = l_attributeValue
	var l_contentValue int64 = p_contentValue
	_ = l_contentValue
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MetaValidation__initFields(this)
	MetaValidation__uset_label(this, l_label)
	if jt(jm_equals_1__hU(l_htmlMetaAttributeData, jgetf_HTTP_EQUIV(HtmlMetaAttributeDataFactory__s_getInstance_0()))) {
		MetaValidation__uset_httpEquiv(this, l_attributeValue)
	} else if jt(jm_equals_1__hU(l_htmlMetaAttributeData, jgetf_NAME(HtmlMetaAttributeDataFactory__s_getInstance_0()))) {
		MetaValidation__uset_name(this, l_attributeValue)
	}
	MetaValidation__uset_content(this, l_contentValue)
	return 0
	return 0
}
func MetaValidation__new_4(p_htmlMetaAttributeData int64, p_label int64, p_attributeValue int64, p_contentValue int64) int64 {
	MetaValidation__clinit()
	var this int64 = jnew(jcid_MetaValidation, jsize_MetaValidation)
	_ = this
	MetaValidation__init_4(this, p_htmlMetaAttributeData, p_label, p_attributeValue, p_contentValue)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MetaValidation__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MetaValidation__initFields(this)
	jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MetaValidation__new_1(p_document int64) int64 {
	MetaValidation__clinit()
	var this int64 = jnew(jcid_MetaValidation, jsize_MetaValidation)
	_ = this
	MetaValidation__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MetaValidation__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(MetaValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(MetaValidation__uget_commonStrings(this)), l_e)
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
func MetaValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(MetaValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func MetaValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func MetaValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func MetaValidation__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_htmlMetaAttributeDataFactory int64 = HtmlMetaAttributeDataFactory__s_getInstance_0()
	_ = l_htmlMetaAttributeDataFactory
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(jgetf_LABEL(HtmlMetaData__s_getInstance_0())), MetaValidation__uget_label(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(jgetf_NAME(l_htmlMetaAttributeDataFactory)), MetaValidation__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(jgetf_HTTP_EQUIV(l_htmlMetaAttributeDataFactory)), MetaValidation__uget_httpEquiv(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(jgetf_CONTENT(l_htmlMetaAttributeDataFactory)), MetaValidation__uget_content(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func MetaValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, jm_toString_0(jgetf_NAME(HtmlMetaData__s_getInstance_0())), jm_toHashMap_0(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

