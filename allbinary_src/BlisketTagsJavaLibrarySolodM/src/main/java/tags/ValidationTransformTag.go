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
// jclass ValidationTransformTag extends TransformTag
// jfield ValidationTransformTag logUtil xslFile logic
var ValidationTransformTag__sinit int64 = 0
func ValidationTransformTag__clinit() int64 {
	if (ValidationTransformTag__sinit != 0) {
		return 0
	}
	ValidationTransformTag__sinit = 1
	TransformTag__clinit()
	return 0
	return 0
}
func ValidationTransformTag__initFields(this int64) int64 {
	ValidationTransformTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationTransformTag__init_0(this int64) int64 {
	TransformTag__init_1(this, ValidatedViewHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	ValidationTransformTag__initFields(this)
	ValidationTransformTag__uset_logic(this, 1)
	return 0
	return 0
}
func ValidationTransformTag__new_0() int64 {
	ValidationTransformTag__clinit()
	var this int64 = jnew(jcid_ValidationTransformTag, jsize_ValidationTransformTag)
	_ = this
	ValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationTransformTag__m_setXsl_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	ValidationTransformTag__uset_xslFile(this, l_value)
	jm_setTemplateFile_1__hS(this, ValidationTransformTag__uget_xslFile(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationTransformTag__m_setLogic_1__pZ(this int64, p_logic int64) int64 {
	var l_logic int64 = p_logic
	_ = l_logic
	ValidationTransformTag__uset_logic(this, l_logic)
	return 0
	return 0
}
func ValidationTransformTag__m_isValid_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_IS_VALID(ValidationTransformTag__uget_commonStrings(this)), 0)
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
			jm_put_4__hSOSU(ValidationTransformTag__uget_logUtil(this), jgetf_EXCEPTION(ValidationTransformTag__uget_commonStrings(this)), this, jgetf_IS_VALID(ValidationTransformTag__uget_commonStrings(this)), l_e)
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
func ValidationTransformTag__m_validationInfo_0(this int64) int64 {
	for {
		var l_addressHelperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_45d8fba34c97, "validationInfo"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hUN(l_method, jm_getHelper_0(this), 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ValidationTransformTag__uget_logUtil(this), jgetf_EXCEPTION(ValidationTransformTag__uget_commonStrings(this)), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func ValidationTransformTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			var l_request int64 = jm_getRequest_0(ValidationTransformTag__uget_pageContext(this))
			_ = l_request
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f63b855d9f83, "ValidationViewTag Start For: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_398ea4445103, "\x0aView FIle: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getObjectFile_0(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_76e4446e2060, "\x0aRequest URI: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getRequestURI_0(l_request))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(ValidationTransformTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(ValidationTransformTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		jm_setHelper_0(this)
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_0(this)) {
			TransformTag__m_doStartTag_0(this)
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_52cff7297e2e, "View File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hU(l_stringBuffer, jm_getObjectFile_0(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4b82343e45f9, "\x0aLogic includes body if true="))
				if (jexc != 0) {
					break
				}
				jm_appendboolean_1__hZ(l_stringBuffer, ValidationTransformTag__uget_logic(this))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(ValidationTransformTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(ValidationTransformTag__uget_tagStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			if jt(ValidationTransformTag__uget_logic(this)) {
				return ValidationTransformTag__uget_EVAL_BODY_INCLUDE(this)
			} else {
				return ValidationTransformTag__uget_SKIP_BODY(this)
			}
		} else {
			jm_print_1(jm_getOut_0(ValidationTransformTag__uget_pageContext(this)), jr_strOf(jm_validationInfo_0(this)))
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_52cff7297e2e, "View File: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hU(l_stringBuffer, jm_getObjectFile_0(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_75a4e22a03d5, "\x0aisValid()=false"))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5d998c99408f, "\x0aLogic skips body if true="))
				if (jexc != 0) {
					break
				}
				jm_appendboolean_1__hZ(l_stringBuffer, ValidationTransformTag__uget_logic(this))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(ValidationTransformTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(ValidationTransformTag__uget_tagStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			if jt(ValidationTransformTag__uget_logic(this)) {
				return ValidationTransformTag__uget_SKIP_BODY(this)
			} else {
				return ValidationTransformTag__uget_EVAL_BODY_INCLUDE(this)
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(ValidationTransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ValidationTransformTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ValidationTransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ValidationTransformTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ValidationTransformTag__m_doEndTag_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(ValidationTransformTag__uget_logUtil(this), jr_literal(&jls_de71e8889d54, "Tag Ended"), this, jr_literal(&jls_73b7a940ba26, "doEndTag"))
		if (jexc != 0) {
			return 0
		}
	}
	ValidationTransformTag__uset_logic(this, 1)
	return TransformTag__m_doEndTag_0(this)
	return 0
	return 0
}
var jls_45d8fba34c97 int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_f63b855d9f83 int64 = 0
var jls_398ea4445103 int64 = 0
var jls_76e4446e2060 int64 = 0
var jls_52cff7297e2e int64 = 0
var jls_4b82343e45f9 int64 = 0
var jls_75a4e22a03d5 int64 = 0
var jls_5d998c99408f int64 = 0
var jls_de71e8889d54 int64 = 0
var jls_73b7a940ba26 int64 = 0

