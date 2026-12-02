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
// jpackage taghelpers
// jclass ValidationViewHelper extends ViewHelper implements ValidationComponentInterface
// jfield ValidationViewHelper logUtil viewInterface
var ValidationViewHelper__sinit int64 = 0
func ValidationViewHelper__clinit() int64 {
	if (ValidationViewHelper__sinit != 0) {
		return 0
	}
	ValidationViewHelper__sinit = 1
	ViewHelper__clinit()
	return 0
	return 0
}
func ValidationViewHelper__initFields(this int64) int64 {
	ValidationViewHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationViewHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ViewHelper__init_2(this, l_hashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	ValidationViewHelper__initFields(this)
	ValidationViewHelper__uset_viewInterface(this, jm_getViewObject_0(this))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(ValidationViewHelper__uget_logUtil(this), jgetf_START(ValidationViewHelper__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(ValidationViewHelper__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ValidationViewHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	ValidationViewHelper__clinit()
	var this int64 = jnew(jcid_ValidationViewHelper, jsize_ValidationViewHelper)
	_ = this
	ValidationViewHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationViewHelper__m_isValid_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ValidationViewHelper__uget_logUtil(this), jr_literal(&jls_7e9619474ebf, "Started"), this, jgetf_IS_VALID(ValidationViewHelper__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return jm_isValid_0(ValidationViewHelper__uget_viewInterface(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationViewHelper__uget_logUtil(this), jgetf_EXCEPTION(ValidationViewHelper__uget_commonStrings(this)), this, jgetf_IS_VALID(ValidationViewHelper__uget_commonStrings(this)), l_e)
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
func ValidationViewHelper__m_validationInfo_0(this int64) int64 {
	for {
		return jm_validationInfo_0(ValidationViewHelper__uget_viewInterface(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationViewHelper__uget_logUtil(this), jgetf_EXCEPTION(ValidationViewHelper__uget_commonStrings(this)), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_dcff2c8ecace, "Unknown Validation Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationViewHelper__m_toValidationInfoDoc_0(this int64) int64 {
	for {
		return jm_toValidationInfoDoc_0(ValidationViewHelper__uget_viewInterface(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationViewHelper__uget_logUtil(this), jgetf_EXCEPTION(ValidationViewHelper__uget_commonStrings(this)), this, jr_literal(&jls_46ce57d687ff, "toValidationInfoDoc()"), l_e)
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
func ValidationViewHelper__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		return jm_toValidationInfoNode_1__hO(ValidationViewHelper__uget_viewInterface(this), l_document)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationViewHelper__uget_logUtil(this), jgetf_EXCEPTION(ValidationViewHelper__uget_commonStrings(this)), this, jr_literal(&jls_7d62e26ba147, "toValidationInfoNode()"), l_e)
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
var jls_7e9619474ebf int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_dcff2c8ecace int64 = 0
var jls_46ce57d687ff int64 = 0
var jls_7d62e26ba147 int64 = 0

