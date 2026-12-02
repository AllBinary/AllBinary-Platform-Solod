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
// jclass StaticPagesTag extends TableTag
// jfield StaticPagesTag logUtil xslFile
var StaticPagesTag__sinit int64 = 0
func StaticPagesTag__clinit() int64 {
	if (StaticPagesTag__sinit != 0) {
		return 0
	}
	StaticPagesTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func StaticPagesTag__initFields(this int64) int64 {
	StaticPagesTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPagesTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StaticPagesTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, StaticPagesHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, StaticPagesRequestHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPagesTag__new_0() int64 {
	StaticPagesTag__clinit()
	var this int64 = jnew(jcid_StaticPagesTag, jsize_StaticPagesTag)
	_ = this
	StaticPagesTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StaticPagesTag__m_setXsl_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StaticPagesTag__uset_xslFile(this, l_value)
	return 0
	return 0
}
func StaticPagesTag__m_generateStaticPages_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(StaticPagesRequestHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), StaticPagesTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_0fd7e0b1996b, "generateStaticPages"), 0)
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
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_c30e433c3e78, "Failed to generate staticpages table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StaticPagesTag__uget_logUtil(this), jgetf_EXCEPTION(StaticPagesTag__uget_commonStrings(this)), this, jr_literal(&jls_86c7fb7c4a43, "generateStaticPages()"), l_e)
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
func StaticPagesTag__m_makePublic_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(StaticPagesRequestHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), StaticPagesTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_a5e7ec37ab4a, "makePublic"), 0)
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
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_bec45377a507, "Failed to makePublic")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StaticPagesTag__uget_logUtil(this), jgetf_EXCEPTION(StaticPagesTag__uget_commonStrings(this)), this, jr_literal(&jls_4dde1707f300, "makePublic()"), l_e)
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
func StaticPagesTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jm_getCommand_0(this) != 0))) {
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), SearchData__sget_GENERATESTATICPAGES()) == 0))) {
					jm_put_2__hSS(jm_getPropertiesHashMap_0(this), jgetf_TEMPLATEFILENAME(TransformInfoData__s_getInstance_0()), StaticPagesTag__uget_xslFile(this))
					if (jexc != 0) {
						break
					}
					var l_output int64 = jm_generateStaticPages_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(StaticPagesTag__uget_pageContext(this)), l_output)
						if (jexc != 0) {
							break
						}
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), SearchData__sget_MAKEPUBLIC()) == 0))) {
					var l_output int64 = jm_makePublic_0(this)
					_ = l_output
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_print_1__hS(jm_getOut_0(StaticPagesTag__uget_pageContext(this)), l_output)
						if (jexc != 0) {
							break
						}
					}
				} else {
					return TableTag__m_doStartTag_0(this)
				}
			}
		}
		return StaticPagesTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(StaticPagesTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StaticPagesTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(StaticPagesTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StaticPagesTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0fd7e0b1996b int64 = 0
var jls_c30e433c3e78 int64 = 0
var jls_86c7fb7c4a43 int64 = 0
var jls_a5e7ec37ab4a int64 = 0
var jls_bec45377a507 int64 = 0
var jls_4dde1707f300 int64 = 0

