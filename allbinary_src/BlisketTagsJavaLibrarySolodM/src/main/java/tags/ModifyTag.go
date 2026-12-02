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
// jclass ModifyTag extends HelperTag
// jfield ModifyTag logUtil
var ModifyTag__sinit int64 = 0
func ModifyTag__clinit() int64 {
	if (ModifyTag__sinit != 0) {
		return 0
	}
	ModifyTag__sinit = 1
	HelperTag__clinit()
	return 0
	return 0
}
func ModifyTag__initFields(this int64) int64 {
	ModifyTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ModifyTag__init_1(this int64, p_tagHelperFactoryInterface int64) int64 {
	var l_tagHelperFactoryInterface int64 = p_tagHelperFactoryInterface
	_ = l_tagHelperFactoryInterface
	HelperTag__init_1(this, l_tagHelperFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	ModifyTag__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(ModifyTag__uget_logUtil(this), jgetf_START(ModifyTag__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(ModifyTag__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ModifyTag__new_1(p_tagHelperFactoryInterface int64) int64 {
	ModifyTag__clinit()
	var this int64 = jnew(jcid_ModifyTag, jsize_ModifyTag)
	_ = this
	ModifyTag__init_1(this, p_tagHelperFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ModifyTag__m_insert_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_67d0156b6733, "insert"), 0)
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
		var l_error int64 = jr_literal(&jls_1ddbada7148a, "Failed to insert")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ModifyTag__uget_logUtil(this), jgetf_EXCEPTION(ModifyTag__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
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
func ModifyTag__m_delete_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jgetf_delete(ModifyTag__uget_commonStrings(this)), 0)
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
		var l_error int64 = jr_literal(&jls_2a41ac1e8c6a, "Failed to delete")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ModifyTag__uget_logUtil(this), jgetf_EXCEPTION(ModifyTag__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
func ModifyTag__m_update_0(this int64) int64 {
	for {
		var l_helperClass int64 = jr_classNameOf(jm_getHelper_0(this))
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_d6b2337271d4, "update"), 0)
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
		var l_error int64 = jr_literal(&jls_a7bd59839ab8, "Failed to update")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ModifyTag__uget_logUtil(this), jgetf_EXCEPTION(ModifyTag__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
func ModifyTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_request int64 = jm_getRequest_0(ModifyTag__uget_pageContext(this))
			_ = l_request
			if (jexc != 0) {
				break
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ca5e851cd26b, "Command: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getCommand_0(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6713935e1579, " Request URI: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hU(l_stringBuffer, jm_getRequestURI_0(l_request))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(ModifyTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(ModifyTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
		}
		if jt(jb((jm_getCommand_0(this) != 0))) {
			jm_setHelper_0(this)
			if (jexc != 0) {
				break
			}
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(l_commonStrings)) == 0))) {
				var l_output int64 = jm_insert_0(this)
				_ = l_output
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_print_1__hS(jm_getOut_0(ModifyTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
					if (jexc != 0) {
						break
					}
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(l_commonStrings)) == 0))) {
				var l_output int64 = jm_delete_0(this)
				_ = l_output
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_print_1__hS(jm_getOut_0(ModifyTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
					if (jexc != 0) {
						break
					}
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(l_commonStrings)) == 0))) {
				var l_output int64 = jm_update_0(this)
				_ = l_output
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGEXTRAOUTPUT(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_print_1__hS(jm_getOut_0(ModifyTag__uget_pageContext(this)), jr_concat(l_output, jr_literal(&jls_2cb5532ce722, "<br />")))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		return ModifyTag__uget_EVAL_BODY_INCLUDE(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(ModifyTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ModifyTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ModifyTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ModifyTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_67d0156b6733 int64 = 0
var jls_1ddbada7148a int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_2a41ac1e8c6a int64 = 0
var jls_096090baca91 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_a7bd59839ab8 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_ca5e851cd26b int64 = 0
var jls_6713935e1579 int64 = 0
var jls_2cb5532ce722 int64 = 0

