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
// jclass PaymentGatewayTag extends TableTag
// jfield PaymentGatewayTag logUtil
var PaymentGatewayTag__sinit int64 = 0
func PaymentGatewayTag__clinit() int64 {
	if (PaymentGatewayTag__sinit != 0) {
		return 0
	}
	PaymentGatewayTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func PaymentGatewayTag__initFields(this int64) int64 {
	PaymentGatewayTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, PaymentGatewayHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, PaymentGatewayHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentGatewayTag__new_0() int64 {
	PaymentGatewayTag__clinit()
	var this int64 = jnew(jcid_PaymentGatewayTag, jsize_PaymentGatewayTag)
	_ = this
	PaymentGatewayTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayTag__m_process_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(PaymentGatewayHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), PaymentGatewayTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_PROCESS(PaymentGatewayTag__uget_commonStrings(this)), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(PaymentGatewayTag__uget_logUtil(this), jr_literal(&jls_14ba18a887d8, "LicensingException"), this, jgetf_PROCESS(PaymentGatewayTag__uget_commonStrings(this)), l_e)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PaymentGatewayTag__uget_logUtil(this), jgetf_EXCEPTION(PaymentGatewayTag__uget_commonStrings(this)), this, jgetf_PROCESS(PaymentGatewayTag__uget_commonStrings(this)), l_e)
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
func PaymentGatewayTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_AUTHORIZEORDEREVALBODYONERROR()) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_AUTHORIZEORDERANDEVALBODY()) == 0)))))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_AUTHORIZEFORMEVALBODYONERROR()) == 0)))))) {
				var l_output int64 = jm_process_0(this)
				_ = l_output
				if (jexc != 0) {
					break
				}
				{
					jm_print_1__hS(jm_getOut_0(PaymentGatewayTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_AUTHORIZEORDEREVALBODYONERROR()) == 0))) {
					return PaymentGatewayTag__uget_SKIP_BODY(this)
				} else {
					return PaymentGatewayTag__uget_EVAL_BODY_INCLUDE(this)
				}
			} else {
				return TableTag__m_doStartTag_0(this)
			}
		}
		return PaymentGatewayTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(PaymentGatewayTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return PaymentGatewayTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_14ba18a887d8 int64 = 0
var jls_2cb5532ce722 int64 = 0

