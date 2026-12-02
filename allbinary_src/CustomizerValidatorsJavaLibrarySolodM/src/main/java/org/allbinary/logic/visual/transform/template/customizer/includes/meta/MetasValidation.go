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
// * II
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.visual.transform.template.customizer.includes.meta
// jclass MetasValidation extends Validation implements DomNodeInterface
// jfield MetasValidation logUtil storeFrontInterface metaValidationVector
var MetasValidation__sinit int64 = 0
func MetasValidation__clinit() int64 {
	if (MetasValidation__sinit != 0) {
		return 0
	}
	MetasValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func MetasValidation__initFields(this int64) int64 {
	MetasValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MetasValidation__init_1(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MetasValidation__initFields(this)
	MetasValidation__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
	if (jexc != 0) {
		return 0
	}
	MetasValidation__uset_metaValidationVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	var l_contentValue int64 = jr_concat(jm_getName_0(MetasValidation__uget_storeFrontInterface(this)), jr_literal(&jls_e9e1503e9a03, " E-Commerce Site"))
	_ = l_contentValue
	if (jexc != 0) {
		return 0
	}
	var l_keywordsMetaValidation int64 = MetaValidation__new_4(jgetf_NAME(HtmlMetaAttributeDataFactory__s_getInstance_0()), jr_literal(&jls_591b4e223d45, "Keywords"), jgetf_KEYWORDS(HtmlMetaAttributeValuesData__s_getInstance_0()), l_contentValue)
	_ = l_keywordsMetaValidation
	if (jexc != 0) {
		return 0
	}
	var l_abstractMetaValidation int64 = MetaValidation__new_4(jgetf_NAME(HtmlMetaAttributeDataFactory__s_getInstance_0()), jr_literal(&jls_af251f46db4c, "Abstract"), jgetf_ABSTRACT(HtmlMetaAttributeValuesData__s_getInstance_0()), l_contentValue)
	_ = l_abstractMetaValidation
	if (jexc != 0) {
		return 0
	}
	var l_descriptionMetaValidation int64 = MetaValidation__new_4(jgetf_NAME(HtmlMetaAttributeDataFactory__s_getInstance_0()), jr_literal(&jls_bf8ee20414b2, "Description"), jgetf_DESCRIPTION(HtmlMetaAttributeValuesData__s_getInstance_0()), l_contentValue)
	_ = l_descriptionMetaValidation
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MetasValidation__uget_metaValidationVector(this), l_keywordsMetaValidation)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MetasValidation__uget_metaValidationVector(this), l_abstractMetaValidation)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(MetasValidation__uget_metaValidationVector(this), l_descriptionMetaValidation)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MetasValidation__new_1(p_storeName int64) int64 {
	MetasValidation__clinit()
	var this int64 = jnew(jcid_MetasValidation, jsize_MetasValidation)
	_ = this
	MetasValidation__init_1(this, p_storeName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MetasValidation__init_b_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MetasValidation__initFields(this)
	jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MetasValidation__new_b_1(p_document int64) int64 {
	MetasValidation__clinit()
	var this int64 = jnew(jcid_MetasValidation, jsize_MetasValidation)
	_ = this
	MetasValidation__init_b_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MetasValidation__m_isValid_0(this int64) int64 {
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
			jm_put_4__hSOSU(MetasValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(MetasValidation__uget_commonStrings(this)), l_e)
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
func MetasValidation__m_validationInfo_0(this int64) int64 {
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
			jm_put_4__hSOSU(MetasValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func MetasValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func MetasValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func MetasValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hU(l_document, jgetf_NAME(HtmlMetasData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_metaArray int64 = jm_toArrayType_1__hA(MetasValidation__uget_metaValidationVector(this), jr_newArray(jm_size_0(MetasValidation__uget_metaValidationVector(this))))
	_ = l_metaArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_metaArray)
	_ = l_size
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N73285 bool = true
		_ = jfirst_N73285
		for {
			if (!jfirst_N73285) {
				l_i = ji((l_i + 1))
			}
			jfirst_N73285 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_metaValidation int64 = jr_aget(l_metaArray, l_i)
			_ = l_metaValidation
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_metaValidation, l_document))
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
var jls_e9e1503e9a03 int64 = 0
var jls_591b4e223d45 int64 = 0
var jls_af251f46db4c int64 = 0
var jls_bf8ee20414b2 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

