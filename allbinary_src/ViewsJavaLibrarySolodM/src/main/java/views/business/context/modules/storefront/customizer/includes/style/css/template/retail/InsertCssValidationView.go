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
// jpackage views.business.context.modules.storefront.customizer.includes.style.css.template.retail
// jclass InsertCssValidationView extends CssCustomizerView implements ValidationComponentInterface
// jfield InsertCssValidationView logUtil
var InsertCssValidationView__sinit int64 = 0
func InsertCssValidationView__clinit() int64 {
	if (InsertCssValidationView__sinit != 0) {
		return 0
	}
	InsertCssValidationView__sinit = 1
	CssCustomizerView__clinit()
	return 0
	return 0
}
func InsertCssValidationView__initFields(this int64) int64 {
	InsertCssValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCssValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	CssCustomizerView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InsertCssValidationView__initFields(this)
	var l_requestHashMap int64 = jm_toHashMap_0(NameSpaceRequestParams__new_1(jm_getPageContext_0(this)))
	_ = l_requestHashMap
	if (jexc != 0) {
		return 0
	}
	InsertCssValidationView__uset_styleValidationInterface(this, CssStyleValidation__new_1(l_requestHashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCssValidationView__new_1(p_transformInfoInterface int64) int64 {
	InsertCssValidationView__clinit()
	var this int64 = jnew(jcid_InsertCssValidationView, jsize_InsertCssValidationView)
	_ = this
	InsertCssValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertCssValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertCssValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertCssValidationView__uget_logUtil(this), jr_literal(&jls_b7bc1a36a551, "Started Validation"), this, jgetf_IS_VALID(InsertCssValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_isValid == 1))) {
			jm_insert_2(CustomizerUtil__s_getInstance_0(), jm_getTransformInfoInterface_0(this), jr_strOf(InsertCssValidationView__uget_styleValidationInterface(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InsertCssValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(InsertCssValidationView__uget_commonStrings(this)), l_e)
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
func InsertCssValidationView__m_validationInfo_0(this int64) int64 {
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InsertCssValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func InsertCssValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertCssValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func InsertCssValidationView__m_view_0(this int64) int64 {
	for {
		return jm_generate_2__hUO(StoreCustomizerComponentUtil__s_getInstance_0(), InsertCssValidationView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InsertCssValidationView__uget_logUtil(this), jgetf_EXCEPTION(InsertCssValidationView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCssValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return CssCustomizerView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_b7bc1a36a551 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0
var jls_31561f353a43 int64 = 0

