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
// jpackage admin.tags
// jclass BasicTextEmailTag extends CustomTagSupport
// jfield BasicTextEmailTag logUtil subject body
var BasicTextEmailTag__sinit int64 = 0
func BasicTextEmailTag__clinit() int64 {
	if (BasicTextEmailTag__sinit != 0) {
		return 0
	}
	BasicTextEmailTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func BasicTextEmailTag__initFields(this int64) int64 {
	BasicTextEmailTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTextEmailTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicTextEmailTag__initFields(this)
	return 0
	return 0
}
func BasicTextEmailTag__new_0() int64 {
	BasicTextEmailTag__clinit()
	var this int64 = jnew(jcid_BasicTextEmailTag, jsize_BasicTextEmailTag)
	_ = this
	BasicTextEmailTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicTextEmailTag__m_setSubject_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	BasicTextEmailTag__uset_subject(this, l_value)
	return 0
	return 0
}
func BasicTextEmailTag__m_setBody_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	BasicTextEmailTag__uset_body(this, l_value)
	return 0
	return 0
}
func BasicTextEmailTag__m_send_0(this int64) int64 {
	for {
		var l_propertiesHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_propertiesHashMap
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_propertiesHashMap, jr_literal(&jls_2d02e0d22eb6, "Subject"), BasicTextEmailTag__uget_subject(this))
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_propertiesHashMap, jr_literal(&jls_6da68a18b05b, "Body"), BasicTextEmailTag__uget_body(this))
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_getInstance_2__hOU(BasicTextEmailHelperFactory__new_0(), l_propertiesHashMap, BasicTextEmailTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_49215f2d42b2, "send"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		jm_invoke_2__hON(l_method, l_anyType, 0)
		if (jexc != 0) {
			break
		}
		return jr_literal(&jls_3be8a35c385d, "Email Sent")
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_78ac5926f95c, "Failed to Send Email.")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicTextEmailTag__uget_logUtil(this), jgetf_EXCEPTION(BasicTextEmailTag__uget_commonStrings(this)), this, jr_literal(&jls_ebc19bc7ee3e, "send()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicTextEmailTag__m_doStartTag_0(this int64) int64 {
	for {
		jm_print_1(jm_getOut_0(BasicTextEmailTag__uget_pageContext(this)), jr_strOf(jm_send_0(this)))
		if (jexc != 0) {
			break
		}
		return BasicTextEmailTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(BasicTextEmailTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return BasicTextEmailTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_2d02e0d22eb6 int64 = 0
var jls_6da68a18b05b int64 = 0
var jls_49215f2d42b2 int64 = 0
var jls_3be8a35c385d int64 = 0
var jls_78ac5926f95c int64 = 0
var jls_ebc19bc7ee3e int64 = 0

