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
// jpackage views.business.context.modules.storefront.customizer.includes.style.theme
// jclass InsertThemeValidationView extends ThemeCustomizerView implements ValidationComponentInterface
// jfield InsertThemeValidationView logUtil requestHashMap
var InsertThemeValidationView__sinit int64 = 0
func InsertThemeValidationView__clinit() int64 {
	if (InsertThemeValidationView__sinit != 0) {
		return 0
	}
	InsertThemeValidationView__sinit = 1
	ThemeCustomizerView__clinit()
	return 0
	return 0
}
func InsertThemeValidationView__initFields(this int64) int64 {
	InsertThemeValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertThemeValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	ThemeCustomizerView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InsertThemeValidationView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(InsertThemeValidationView__uget_logUtil(this), jgetf_CONSTRUCTOR(InsertThemeValidationView__uget_commonStrings(this)), this, jr_literal(&jls_ee3f2a01e44c, "started"))
		if (jexc != 0) {
			return 0
		}
	}
	InsertThemeValidationView__uset_requestHashMap(this, jm_toHashMap_0(NameSpaceRequestParams__new_1(jm_getPageContext_0(this))))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(InsertThemeValidationView__uget_logUtil(this), jgetf_CONSTRUCTOR(InsertThemeValidationView__uget_commonStrings(this)), this, jr_literal(&jls_527b4ad1f14e, "begin loading theme"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func InsertThemeValidationView__new_1(p_transformInfoInterface int64) int64 {
	InsertThemeValidationView__clinit()
	var this int64 = jnew(jcid_InsertThemeValidationView, jsize_InsertThemeValidationView)
	_ = this
	InsertThemeValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertThemeValidationView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertThemeValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertThemeValidationView__uget_logUtil(this), jr_literal(&jls_b7bc1a36a551, "Started Validation"), this, jgetf_IS_VALID(InsertThemeValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_themeValidation int64 = ThemeValidation__new_2(jm_getTransformInfoInterface_0(this), InsertThemeValidationView__uget_requestHashMap(this))
		_ = l_themeValidation
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_isValid_0(l_themeValidation) == 0))) {
			l_isValid = 0
		}
		InsertThemeValidationView__uset_validationInterface(this, jm_getCssStyleValidation_0(l_themeValidation))
		if (jexc != 0) {
			break
		}
		l_isValid = jm_isValid_0(InsertThemeValidationView__uget_validationInterface(this))
		if (jexc != 0) {
			break
		}
		if jt(jb((l_isValid == 1))) {
			jm_insert_2(CustomizerUtil__s_getInstance_0(), jm_getTransformInfoInterface_0(this), jr_strOf(InsertThemeValidationView__uget_validationInterface(this)))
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
			jm_put_4__hSOSU(InsertThemeValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(InsertThemeValidationView__uget_commonStrings(this)), l_e)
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
func InsertThemeValidationView__m_validationInfo_0(this int64) int64 {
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
			jm_put_4__hSOSU(InsertThemeValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func InsertThemeValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertThemeValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func InsertThemeValidationView__m_view_0(this int64) int64 {
	for {
		return jm_generate_2__hUO(StoreCustomizerComponentUtil__s_getInstance_0(), InsertThemeValidationView__uget_abeClientInformation(this), jm_getTransformInfoInterface_0(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InsertThemeValidationView__uget_logUtil(this), jgetf_EXCEPTION(InsertThemeValidationView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
func InsertThemeValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return ThemeCustomizerView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_ee3f2a01e44c int64 = 0
var jls_527b4ad1f14e int64 = 0
var jls_b7bc1a36a551 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0
var jls_31561f353a43 int64 = 0

