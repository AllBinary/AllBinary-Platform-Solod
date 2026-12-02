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
// jpackage org.allbinary.logic.communication.http.request
// jclass AbResponseHandler extends Object
// jfield AbResponseHandler logUtil
var AbResponseHandler__sinit int64 = 0
func AbResponseHandler__clinit() int64 {
	if (AbResponseHandler__sinit != 0) {
		return 0
	}
	AbResponseHandler__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AbResponseHandler__initFields(this int64) int64 {
	AbResponseHandler__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbResponseHandler__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AbResponseHandler__initFields(this)
	return 0
	return 0
}
func AbResponseHandler__new_0() int64 {
	AbResponseHandler__clinit()
	var this int64 = jnew(jcid_AbResponseHandler, jsize_AbResponseHandler)
	_ = this
	AbResponseHandler__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbResponseHandler__s_sendJspTagRedirect_2__pOO(p_pageContext int64, p_e int64) int64 {
	AbResponseHandler__clinit()
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_e int64 = p_e
	_ = l_e
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_2515ffc0fe3a, "Jsp Tag Exception"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_23c644c4725d, "sendJspRedirect()"), l_e)
			if (jexc != 0) {
				break
			}
		}
		AbResponseHandler__s_sendRedirect_2__hOS(l_pageContext, jgetf_ERRORPAGE(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e2 int64 = jexc
		_ = l_e2
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_eb0c19d31cca, "Exception in Redirect Handling"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_20b314a8801d, "sendJspRedirect"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(JspTagException__new_0())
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
func AbResponseHandler__s_sendServletRedirect_2__pOO(p_pageContext int64, p_e int64) int64 {
	AbResponseHandler__clinit()
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_e int64 = p_e
	_ = l_e
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_2515ffc0fe3a, "Jsp Tag Exception"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_23c644c4725d, "sendJspRedirect()"), l_e)
			if (jexc != 0) {
				break
			}
		}
		AbResponseHandler__s_sendRedirect_2__hOS(l_pageContext, jgetf_ERRORPAGE(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e2 int64 = jexc
		_ = l_e2
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_eb0c19d31cca, "Exception in Redirect Handling"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_20b314a8801d, "sendJspRedirect"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(ServletException__new_0())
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
func AbResponseHandler__s_sendJspTagLicensingRedirect_2__pOO(p_pageContext int64, p_e int64) int64 {
	AbResponseHandler__clinit()
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_e int64 = p_e
	_ = l_e
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_2e3fbdb13aeb, "Licensing Exception"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_d138d4864e8f, "sendJspTagLicensingRedirect()"), l_e)
			if (jexc != 0) {
				break
			}
		}
		AbResponseHandler__s_sendRedirect_2__hOS(l_pageContext, jgetf_LICENSEERRORPAGE(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e2 int64 = jexc
		_ = l_e2
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_eb0c19d31cca, "Exception in Redirect Handling"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_80c63851a81e, "sendJspTagLicensingRedirect"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(JspTagException__new_0())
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
func AbResponseHandler__s_sendServletLicensingRedirect_2__pOO(p_pageContext int64, p_e int64) int64 {
	AbResponseHandler__clinit()
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_e int64 = p_e
	_ = l_e
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_2e3fbdb13aeb, "Licensing Exception"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_b0f34d3c9e54, "sendServletLicensingRedirect()"), l_e)
			if (jexc != 0) {
				break
			}
		}
		AbResponseHandler__s_sendRedirect_2__hOS(l_pageContext, jgetf_LICENSEERRORPAGE(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e2 int64 = jexc
		_ = l_e2
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSSSO(l_logUtil, jr_literal(&jls_eb0c19d31cca, "Exception in Redirect Handling"), jr_literal(&jls_d93d64fef6e6, "AbResponseHandler"), jr_literal(&jls_681f22fc0b72, "sendServletLicensingRedirect"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(ServletException__new_0())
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
func AbResponseHandler__s_sendRedirect_2__pOS(p_pageContext int64, p_page int64) int64 {
	AbResponseHandler__clinit()
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	var l_page int64 = p_page
	_ = l_page
	var l_request int64 = jm_getRequest_0(l_pageContext)
	_ = l_request
	if (jexc != 0) {
		return 0
	}
	var l_response int64 = jm_getResponse_0(l_pageContext)
	_ = l_response
	if (jexc != 0) {
		return 0
	}
	var l_requestDispatcher int64 = jm_getRequestDispatcher_1__hS(l_request, l_page)
	_ = l_requestDispatcher
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isCommitted_0(l_response)) {
		jm_sendRedirect_1__hS(l_response, l_page)
		if (jexc != 0) {
			return 0
		}
	} else {
		for {
			jm_forward_2__hOO(l_requestDispatcher, l_request, l_response)
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e int64 = jexc
			_ = l_e
			jexc = 0
			jm_print_1__hS(jm_getOut_0(l_pageContext), jr_concat(jr_literal(&jls_b1867a11ff92, "Error: "), l_page))
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_2515ffc0fe3a int64 = 0
var jls_d93d64fef6e6 int64 = 0
var jls_23c644c4725d int64 = 0
var jls_eb0c19d31cca int64 = 0
var jls_20b314a8801d int64 = 0
var jls_2e3fbdb13aeb int64 = 0
var jls_d138d4864e8f int64 = 0
var jls_80c63851a81e int64 = 0
var jls_b0f34d3c9e54 int64 = 0
var jls_681f22fc0b72 int64 = 0
var jls_b1867a11ff92 int64 = 0

