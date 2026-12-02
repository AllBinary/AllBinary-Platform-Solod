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
// jpackage views.business.context.modules.storefront.customizer.hedges.header
// jclass InsertHeaderValidationView extends TopBarView implements ValidationComponentInterface
// jfield InsertHeaderValidationView logUtil LOGOPATH
var InsertHeaderValidationView__sinit int64 = 0
func InsertHeaderValidationView__clinit() int64 {
	if (InsertHeaderValidationView__sinit != 0) {
		return 0
	}
	InsertHeaderValidationView__sinit = 1
	TopBarView__clinit()
	return 0
	return 0
}
func InsertHeaderValidationView__initFields(this int64) int64 {
	InsertHeaderValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InsertHeaderValidationView__uset_LOGOPATH(this, jr_literal(&jls_215dd4dc45c2, "logo/"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertHeaderValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	TopBarView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InsertHeaderValidationView__initFields(this)
	var l_multipartRequestHashMap int64 = jm_toHashMap_0(MultipartRequestParams__new_1(jm_getPageContext_0(this)))
	_ = l_multipartRequestHashMap
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(jm_getStoreName_0(jm_getWeblisketSession_0(this)))
	_ = l_storeFrontInterface
	if (jexc != 0) {
		return 0
	}
	var l_fullPath int64 = jr_concat(jr_concat(URLGLOBALS__s_getWebappPath_0(), jm_getCurrentHostNamePath_0(l_storeFrontInterface)), InsertHeaderValidationView__uget_LOGOPATH(this))
	_ = l_fullPath
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_multipartRequestHashMap, jgetf_IMAGEPATH(LogoData__s_getInstance_0()), l_fullPath)
	if (jexc != 0) {
		return 0
	}
	InsertHeaderValidationView__uset_heading(this, HeadingValidation__new_1(l_multipartRequestHashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertHeaderValidationView__new_1(p_transformInfoInterface int64) int64 {
	InsertHeaderValidationView__clinit()
	var this int64 = jnew(jcid_InsertHeaderValidationView, jsize_InsertHeaderValidationView)
	_ = this
	InsertHeaderValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertHeaderValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertHeaderValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertHeaderValidationView__uget_logUtil(this), jr_literal(&jls_25c53d6917c2, "topbarValidation"), this, jgetf_IS_VALID(InsertHeaderValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_isValid int64 = jm_isValid_0(InsertHeaderValidationView__uget_heading(this))
		_ = l_isValid
		if (jexc != 0) {
			break
		}
		if jt(jb((l_isValid == 1))) {
			jm_insert_2(CustomizerUtil__s_getInstance_0(), jm_getTransformInfoInterface_0(this), jr_strOf(this))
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
			jm_put_4__hSOSU(InsertHeaderValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(InsertHeaderValidationView__uget_commonStrings(this)), l_e)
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
func InsertHeaderValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hU(l_stringBuffer, jm_validationInfo_0(InsertHeaderValidationView__uget_heading(this)))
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
			jm_put_4__hSOSU(InsertHeaderValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func InsertHeaderValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertHeaderValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func InsertHeaderValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return TopBarView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_215dd4dc45c2 int64 = 0
var jls_25c53d6917c2 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

