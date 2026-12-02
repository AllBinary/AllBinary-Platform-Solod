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
// jpackage views.business.context.modules.storefront.customizer.bodies.generic.title
// jclass NewTitleBodyValidationView extends TitleBodyCustomizerView implements ValidationComponentInterface
// jfield NewTitleBodyValidationView logUtil
var NewTitleBodyValidationView__sinit int64 = 0
func NewTitleBodyValidationView__clinit() int64 {
	if (NewTitleBodyValidationView__sinit != 0) {
		return 0
	}
	NewTitleBodyValidationView__sinit = 1
	TitleBodyCustomizerView__clinit()
	return 0
	return 0
}
func NewTitleBodyValidationView__initFields(this int64) int64 {
	NewTitleBodyValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewTitleBodyValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	TitleBodyCustomizerView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	NewTitleBodyValidationView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(NewTitleBodyValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_1800a39e959b, "NewTitleBodyValidationView()"))
		if (jexc != 0) {
			return 0
		}
	}
	NewTitleBodyValidationView__uset_titleBody(this, TitleBodyValidation__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func NewTitleBodyValidationView__new_1(p_transformInfoInterface int64) int64 {
	NewTitleBodyValidationView__clinit()
	var this int64 = jnew(jcid_NewTitleBodyValidationView, jsize_NewTitleBodyValidationView)
	_ = this
	NewTitleBodyValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewTitleBodyValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewTitleBodyValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(NewTitleBodyValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(jm_getTransformInfoInterface_0(this))), this, jgetf_IS_VALID(NewTitleBodyValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		{
			jm_insert_2(CustomizerUtil__s_getInstance_0(), jm_getTransformInfoInterface_0(this), jr_strOf(NewTitleBodyValidationView__uget_titleBody(this)))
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
			jm_put_4__hSOSU(NewTitleBodyValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(NewTitleBodyValidationView__uget_commonStrings(this)), l_e)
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
func NewTitleBodyValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(NewTitleBodyValidationView__uget_titleBody(this)))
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
			jm_put_4__hSOSU(NewTitleBodyValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func NewTitleBodyValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewTitleBodyValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func NewTitleBodyValidationView__m_view_0(this int64) int64 {
	return jm_view_1__hO(ValidationOnlyTempUtil__s_getInstance_0(), this)
	return 0
	return 0
}
func NewTitleBodyValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return TitleBodyCustomizerView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_95d0474112b5 int64 = 0
var jls_1800a39e959b int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

