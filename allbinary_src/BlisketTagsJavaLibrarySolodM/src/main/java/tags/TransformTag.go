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
// jclass TransformTag extends TransformInfoTag
// jfield TransformTag logUtil
var TransformTag__sinit int64 = 0
func TransformTag__clinit() int64 {
	if (TransformTag__sinit != 0) {
		return 0
	}
	TransformTag__sinit = 1
	TransformInfoTag__clinit()
	return 0
	return 0
}
func TransformTag__initFields(this int64) int64 {
	TransformTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformTag__init_0(this int64) int64 {
	TransformInfoTag__init_1(this, ViewHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	TransformTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformTag__uget_logUtil(this), jgetf_START(TransformTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TransformTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformTag__new_0() int64 {
	TransformTag__clinit()
	var this int64 = jnew(jcid_TransformTag, jsize_TransformTag)
	_ = this
	TransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformTag__init_1(this int64, p_tagHelperFactoryInterface int64) int64 {
	var l_tagHelperFactoryInterface int64 = p_tagHelperFactoryInterface
	_ = l_tagHelperFactoryInterface
	TransformInfoTag__init_1(this, l_tagHelperFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	TransformTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(TransformTag__uget_logUtil(this), jgetf_START(TransformTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(TransformTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformTag__new_1(p_tagHelperFactoryInterface int64) int64 {
	TransformTag__clinit()
	var this int64 = jnew(jcid_TransformTag, jsize_TransformTag)
	_ = this
	TransformTag__init_1(this, p_tagHelperFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformTag__m_view_0(this int64) int64 {
	for {
		var l_result int64 = jm_invoke_2__hUN(jm_getMethod_2__hSN(jr_classNameOf(jm_getHelper_0(this)), jr_literal(&jls_083325d7625d, "view"), 0), jm_getHelper_0(this), 0)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformTag__uget_logUtil(this), jgetf_EXCEPTION(TransformTag__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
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
func TransformTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformTag__uget_logUtil(this), jr_concat(jr_literal(&jls_3dd7cd64a611, "Creating with: \x0a"), jm_toString_0(jm_getPropertiesHashMap_0(this))), this, jgetf_DO_START_TAG(TransformTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1b6bc387f3f6, "ViewTag Start For: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c401f780d4c3, "\x0aViewFile: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getObjectFile_0(this))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(TransformTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(TransformTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		jm_setHelper_0(this)
		if (jexc != 0) {
			break
		}
		jm_print_1(jm_getOut_0(TransformTag__uget_pageContext(this)), jr_strOf(jm_view_0(this)))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformTag__uget_logUtil(this), jr_literal(&jls_303dd01d25e3, "Tag End"), this, jgetf_DO_START_TAG(TransformTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return TransformTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(TransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TransformTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(TransformTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TransformTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_083325d7625d int64 = 0
var jls_31561f353a43 int64 = 0
var jls_3dd7cd64a611 int64 = 0
var jls_1b6bc387f3f6 int64 = 0
var jls_c401f780d4c3 int64 = 0
var jls_303dd01d25e3 int64 = 0

