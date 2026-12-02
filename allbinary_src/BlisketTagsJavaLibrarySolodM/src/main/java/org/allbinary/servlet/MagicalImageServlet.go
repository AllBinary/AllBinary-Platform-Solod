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
// jpackage org.allbinary.servlet
// jclass MagicalImageServlet extends HttpServlet
// jfield MagicalImageServlet logUtil commonStrings
var MagicalImageServlet__sinit int64 = 0
func MagicalImageServlet__clinit() int64 {
	if (MagicalImageServlet__sinit != 0) {
		return 0
	}
	MagicalImageServlet__sinit = 1
	HttpServlet__clinit()
	return 0
	return 0
}
func MagicalImageServlet__initFields(this int64) int64 {
	MagicalImageServlet__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MagicalImageServlet__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MagicalImageServlet__init_0(this int64) int64 {
	HttpServlet__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MagicalImageServlet__initFields(this)
	return 0
}
func MagicalImageServlet__new_0() int64 {
	MagicalImageServlet__clinit()
	var this int64 = jnew(jcid_MagicalImageServlet, jsize_MagicalImageServlet)
	_ = this
	MagicalImageServlet__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MagicalImageServlet__m_processRequest_2__pOO(this int64, p_request int64, p_response int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	var l_response int64 = p_response
	_ = l_response
	var l_inputStream int64 = 0
	_ = l_inputStream
	for {
		jm_init_1__hO(BlisketServletUtil__s_getInstance_0(), l_request)
		if (jexc != 0) {
			break
		}
		var l_requestURI int64 = jm_getRequestURI_0(l_request)
		_ = l_requestURI
		if (jexc != 0) {
			break
		}
		var l_file int64 = AbFile__s_createAbFile_1__hS(jr_concat(URLGLOBALS__s_getWebappPath_0(), l_requestURI))
		_ = l_file
		if (jexc != 0) {
			break
		}
		l_inputStream = jm_getFileAnyWhere_1__hO(CloudStreamUtil__s_getInstance_0(), l_file)
		if (jexc != 0) {
			break
		}
		var l_outputStream int64 = ByteArrayOutputStream__new_1(8000)
		_ = l_outputStream
		if (jexc != 0) {
			break
		}
		var l_byteArray int64 = jm_getByteArray_3__hOOA(StreamUtil__s_getInstance_0(), l_inputStream, l_outputStream, jr_newArray(16384))
		_ = l_byteArray
		if (jexc != 0) {
			break
		}
		jm_setContentType_1__hS(l_response, jr_literal(&jls_dca07790b5e0, "image/jpeg;charset=utf-8"))
		if (jexc != 0) {
			break
		}
		jm_write_1__hA(jm_getOutputStream_0(l_response), l_byteArray)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(MagicalImageServlet__uget_logUtil(this), jgetf_EXCEPTION(MagicalImageServlet__uget_commonStrings(this)), this, jr_literal(&jls_a3e7426fc484, "processRequest()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	{
		var jsave_N71279 int64 = jexc
		_ = jsave_N71279
		jexc = 0
		jm_close_1__hU(StreamUtil__s_getInstance_0(), jm_getOutputStream_0(l_response))
		if (jexc != 0) {
			return 0
		}
		if jt(jnot(jm_close_1__hO(StreamUtil__s_getInstance_0(), l_inputStream))) {
			jm_sendError_1__hU(l_response, HttpServletResponse__sget_SC_NOT_FOUND())
			if (jexc != 0) {
				return 0
			}
		}
		if (jexc == 0) {
			jexc = jsave_N71279
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MagicalImageServlet__m_doGet_2__pOO(this int64, p_request int64, p_response int64) int64 {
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
func MagicalImageServlet__m_doPost_2__pOO(this int64, p_request int64, p_response int64) int64 {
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
func MagicalImageServlet__m_getServletInfo_0(this int64) int64 {
	return jr_literal(&jls_b8fb0aa9a490, "Serves Up Image From Local or Cloud")
	return 0
	return 0
}
var jls_dca07790b5e0 int64 = 0
var jls_a3e7426fc484 int64 = 0
var jls_b8fb0aa9a490 int64 = 0

