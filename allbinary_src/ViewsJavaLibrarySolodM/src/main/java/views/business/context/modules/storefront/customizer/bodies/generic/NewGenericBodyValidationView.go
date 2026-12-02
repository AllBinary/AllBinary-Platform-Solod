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
// jpackage views.business.context.modules.storefront.customizer.bodies.generic
// jclass NewGenericBodyValidationView extends GenericBodyCustomizerView implements ValidationComponentInterface
// jfield NewGenericBodyValidationView logUtil
var NewGenericBodyValidationView__sinit int64 = 0
func NewGenericBodyValidationView__clinit() int64 {
	if (NewGenericBodyValidationView__sinit != 0) {
		return 0
	}
	NewGenericBodyValidationView__sinit = 1
	GenericBodyCustomizerView__clinit()
	return 0
	return 0
}
func NewGenericBodyValidationView__initFields(this int64) int64 {
	NewGenericBodyValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewGenericBodyValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	GenericBodyCustomizerView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	NewGenericBodyValidationView__initFields(this)
	NewGenericBodyValidationView__uset_body(this, GenericBodyValidation__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewGenericBodyValidationView__new_1(p_transformInfoInterface int64) int64 {
	NewGenericBodyValidationView__clinit()
	var this int64 = jnew(jcid_NewGenericBodyValidationView, jsize_NewGenericBodyValidationView)
	_ = this
	NewGenericBodyValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewGenericBodyValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewGenericBodyValidationView__m_isValid_0(this int64) int64 {
	for {
		{
			jm_insert_2(CustomizerUtil__s_getInstance_0(), jm_getTransformInfoInterface_0(this), jr_strOf(NewGenericBodyValidationView__uget_body(this)))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(NewGenericBodyValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(NewGenericBodyValidationView__uget_commonStrings(this)), l_e)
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
func NewGenericBodyValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(NewGenericBodyValidationView__uget_body(this)))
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
			jm_put_4__hSOSU(NewGenericBodyValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func NewGenericBodyValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewGenericBodyValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func NewGenericBodyValidationView__m_view_0(this int64) int64 {
	return jm_view_1__hO(ValidationOnlyTempUtil__s_getInstance_0(), this)
	return 0
	return 0
}
func NewGenericBodyValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return GenericBodyCustomizerView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_bc0fab22a556 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

