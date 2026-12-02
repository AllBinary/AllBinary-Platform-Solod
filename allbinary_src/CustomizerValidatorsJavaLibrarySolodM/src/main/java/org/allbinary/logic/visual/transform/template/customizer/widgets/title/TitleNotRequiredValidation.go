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
// jpackage org.allbinary.logic.visual.transform.template.customizer.widgets.title
// jclass TitleNotRequiredValidation extends TitleView implements ValidationInterface
// jfield TitleNotRequiredValidation logUtil
var TitleNotRequiredValidation__sinit int64 = 0
func TitleNotRequiredValidation__clinit() int64 {
	if (TitleNotRequiredValidation__sinit != 0) {
		return 0
	}
	TitleNotRequiredValidation__sinit = 1
	TitleView__clinit()
	return 0
	return 0
}
func TitleNotRequiredValidation__initFields(this int64) int64 {
	TitleNotRequiredValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TitleNotRequiredValidation__init_0(this int64) int64 {
	TitleView__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TitleNotRequiredValidation__initFields(this)
	return 0
	return 0
}
func TitleNotRequiredValidation__new_0() int64 {
	TitleNotRequiredValidation__clinit()
	var this int64 = jnew(jcid_TitleNotRequiredValidation, jsize_TitleNotRequiredValidation)
	_ = this
	TitleNotRequiredValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleNotRequiredValidation__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	TitleView__init_1(this, l_node)
	if (jexc != 0) {
		return 0
	}
	TitleNotRequiredValidation__initFields(this)
	return 0
	return 0
}
func TitleNotRequiredValidation__new_1(p_node int64) int64 {
	TitleNotRequiredValidation__clinit()
	var this int64 = jnew(jcid_TitleNotRequiredValidation, jsize_TitleNotRequiredValidation)
	_ = this
	TitleNotRequiredValidation__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleNotRequiredValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	TitleView__init_1(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	TitleNotRequiredValidation__initFields(this)
	return 0
	return 0
}
func TitleNotRequiredValidation__new_b_1(p_hashMap int64) int64 {
	TitleNotRequiredValidation__clinit()
	var this int64 = jnew(jcid_TitleNotRequiredValidation, jsize_TitleNotRequiredValidation)
	_ = this
	TitleNotRequiredValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TitleNotRequiredValidation__m_isValid_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TitleNotRequiredValidation__uget_logUtil(this), jgetf_START(TitleNotRequiredValidation__uget_commonStrings(this)), this, jgetf_IS_VALID(TitleNotRequiredValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_valid int64 = 1
		_ = l_valid
		if jt(jnot(jm_isValidNotRequired_3__hUII(StringValidationUtil__s_getInstance_0(), jm_getTitle_0(this), 0, jgetf_MAXLEN(TitleData__s_getInstance_0())))) {
			l_valid = 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_024577a7ffa4, "Title: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getTitle_0(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b16cac5d7499, "End: "))
			if (jexc != 0) {
				break
			}
			jm_appendboolean_1__hO(l_stringBuffer, l_valid)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(TitleNotRequiredValidation__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(TitleNotRequiredValidation__uget_commonStrings(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TitleNotRequiredValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(TitleNotRequiredValidation__uget_commonStrings(this)), l_e)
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
func TitleNotRequiredValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3c08d2613900, "Title is not valid."))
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
			jm_put_4__hSOSU(TitleNotRequiredValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func TitleNotRequiredValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func TitleNotRequiredValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_024577a7ffa4 int64 = 0
var jls_b16cac5d7499 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_3c08d2613900 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

