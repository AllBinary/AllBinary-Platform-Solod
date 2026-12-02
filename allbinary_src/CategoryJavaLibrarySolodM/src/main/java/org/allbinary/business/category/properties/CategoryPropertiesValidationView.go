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
// jpackage org.allbinary.business.category.properties
// jclass CategoryPropertiesValidationView extends CategoryPropertiesView implements ValidationInterface
// jfield CategoryPropertiesValidationView logUtil
var CategoryPropertiesValidationView__sinit int64 = 0
func CategoryPropertiesValidationView__clinit() int64 {
	if (CategoryPropertiesValidationView__sinit != 0) {
		return 0
	}
	CategoryPropertiesValidationView__sinit = 1
	CategoryPropertiesView__clinit()
	return 0
	return 0
}
func CategoryPropertiesValidationView__initFields(this int64) int64 {
	CategoryPropertiesValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryPropertiesValidationView__init_1(this int64, p_categoryPropertiesInterface int64) int64 {
	var l_categoryPropertiesInterface int64 = p_categoryPropertiesInterface
	_ = l_categoryPropertiesInterface
	CategoryPropertiesView__init_1(this, l_categoryPropertiesInterface)
	if (jexc != 0) {
		return 0
	}
	CategoryPropertiesValidationView__initFields(this)
	return 0
	return 0
}
func CategoryPropertiesValidationView__new_1(p_categoryPropertiesInterface int64) int64 {
	CategoryPropertiesValidationView__clinit()
	var this int64 = jnew(jcid_CategoryPropertiesValidationView, jsize_CategoryPropertiesValidationView)
	_ = this
	CategoryPropertiesValidationView__init_1(this, p_categoryPropertiesInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryPropertiesValidationView__m_isValid_0(this int64) int64 {
	return jm_isValid_0(CategoryPropertiesValidationView__uget_categoryPropertiesInterface(this))
	return 0
	return 0
}
func CategoryPropertiesValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(CategoryPropertiesValidationView__uget_categoryPropertiesInterface(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(CategoryPropertiesValidationView__uget_logUtil(this), jr_literal(&jls_9015c58e1554, "Failed to generate validation info error"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_b1b71f4fd643, "Error Validating Data")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryPropertiesValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryPropertiesValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_9015c58e1554 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_b1b71f4fd643 int64 = 0

