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
// jpackage servlet.request
// jclass RequestHandler extends HttpServlet
// jfield RequestHandler logUtil
var RequestHandler__sinit int64 = 0
func RequestHandler__clinit() int64 {
	if (RequestHandler__sinit != 0) {
		return 0
	}
	RequestHandler__sinit = 1
	HttpServlet__clinit()
	return 0
	return 0
}
func RequestHandler__initFields(this int64) int64 {
	RequestHandler__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestHandler__init_0(this int64) int64 {
	HttpServlet__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return RequestHandler__initFields(this)
	return 0
}
func RequestHandler__new_0() int64 {
	RequestHandler__clinit()
	var this int64 = jnew(jcid_RequestHandler, jsize_RequestHandler)
	_ = this
	RequestHandler__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RequestHandler__m_init_1__pO(this int64, p_config int64) int64 {
	var l_config int64 = p_config
	_ = l_config
	HttpServlet__m_init_1__hO(this, l_config)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestHandler__m_destroy_0(this int64) int64 {
	return 0
	return 0
}
func RequestHandler__m_processRequest_2__pOO(this int64, p_request int64, p_response int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_response int64 = p_response
	_ = l_response
	for {
		jm_setContentType_1__hS(l_response, jr_literal(&jls_a25bab693fe8, "text/html"))
		if (jexc != 0) {
			break
		}
		var l_out int64 = jm_getWriter_0(l_response)
		_ = l_out
		if (jexc != 0) {
			break
		}
		var l_workflowInterface int64 = RequestWorkFlowFactory__s_getInstance_4__hOOUU(l_request, l_response, jm_getServletConfig_0(this), jm_getServletContext_0(this))
		_ = l_workflowInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((l_workflowInterface != 0))) {
			jm_print_1__hU(l_out, jm_process_0(l_workflowInterface))
			if (jexc != 0) {
				break
			}
		}
		jm_flush_0(l_out)
		if (jexc != 0) {
			break
		}
		jm_close_0(l_out)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SERVLETERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RequestHandler__uget_logUtil(this), jr_literal(&jls_7f28b2582be6, "Servlet LicensingException"), this, jr_literal(&jls_a3e7426fc484, "processRequest()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jm_sendRedirect_1__hU(l_response, jgetf_LICENSEERRORPAGE(jgetf_URLGLOBALS(jgetf_globals(RequestHandler__uget_abcs(this)))))
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SERVLETERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(RequestHandler__uget_logUtil(this), jr_literal(&jls_6defd771ed2c, "Servlet Exception"), this, jr_literal(&jls_a3e7426fc484, "processRequest()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jm_sendRedirect_1__hU(l_response, jgetf_ERRORPAGE(jgetf_URLGLOBALS(jgetf_globals(RequestHandler__uget_abcs(this)))))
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
func RequestHandler__m_doGet_2__pOO(this int64, p_request int64, p_response int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_response int64 = p_response
	_ = l_response
	jm_processRequest_2__hOO(this, l_request, l_response)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestHandler__m_doPost_2__pOO(this int64, p_request int64, p_response int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_response int64 = p_response
	_ = l_response
	jm_processRequest_2__hOO(this, l_request, l_response)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestHandler__m_getServletInfo_0(this int64) int64 {
	return jr_literal(&jls_630ef4794db8, "WorkFlow Request Handler")
	return 0
	return 0
}
var jls_a25bab693fe8 int64 = 0
var jls_7f28b2582be6 int64 = 0
var jls_a3e7426fc484 int64 = 0
var jls_6defd771ed2c int64 = 0
var jls_630ef4794db8 int64 = 0

