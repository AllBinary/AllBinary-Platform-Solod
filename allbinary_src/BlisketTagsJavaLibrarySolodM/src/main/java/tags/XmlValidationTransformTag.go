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
// jpackage tags
// jclass XmlValidationTransformTag extends TransformTag
// jfield XmlValidationTransformTag logUtil
var XmlValidationTransformTag__sinit int64 = 0
func XmlValidationTransformTag__clinit() int64 {
	if (XmlValidationTransformTag__sinit != 0) {
		return 0
	}
	XmlValidationTransformTag__sinit = 1
	TransformTag__clinit()
	return 0
	return 0
}
func XmlValidationTransformTag__initFields(this int64) int64 {
	XmlValidationTransformTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func XmlValidationTransformTag__init_0(this int64) int64 {
	TransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	XmlValidationTransformTag__initFields(this)
	return 0
	return 0
}
func XmlValidationTransformTag__new_0() int64 {
	XmlValidationTransformTag__clinit()
	var this int64 = jnew(jcid_XmlValidationTransformTag, jsize_XmlValidationTransformTag)
	_ = this
	XmlValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func XmlValidationTransformTag__m_isValid_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_IS_VALID(XmlValidationTransformTag__uget_commonStrings(this)), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hUN(l_method, jm_getHelper_0(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(XmlValidationTransformTag__uget_logUtil(this), jgetf_EXCEPTION(XmlValidationTransformTag__uget_commonStrings(this)), this, jgetf_IS_VALID(XmlValidationTransformTag__uget_commonStrings(this)), l_e)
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
func XmlValidationTransformTag__m_doStartTag_0(this int64) int64 {
	for {
		jm_setHelper_0(this)
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_0(this)) {
			TransformTag__m_doStartTag_0(this)
			if (jexc != 0) {
				break
			}
			return XmlValidationTransformTag__uget_EVAL_BODY_INCLUDE(this)
		} else {
			TransformTag__m_doStartTag_0(this)
			if (jexc != 0) {
				break
			}
			return XmlValidationTransformTag__uget_SKIP_BODY(this)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(XmlValidationTransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return XmlValidationTransformTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(XmlValidationTransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return XmlValidationTransformTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

