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
// jclass MultipartRequestParams extends RequestParams
// jfield MultipartRequestParams logUtil special
var MultipartRequestParams__sinit int64 = 0
func MultipartRequestParams__clinit() int64 {
	if (MultipartRequestParams__sinit != 0) {
		return 0
	}
	MultipartRequestParams__sinit = 1
	RequestParams__clinit()
	return 0
	return 0
}
func MultipartRequestParams__initFields(this int64) int64 {
	MultipartRequestParams__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	MultipartRequestParams__uset_special(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParams__init_1(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	RequestParams__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MultipartRequestParams__initFields(this)
	jm_processMultipartRequest_1__hO(this, l_request)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParams__new_1(p_request int64) int64 {
	MultipartRequestParams__clinit()
	var this int64 = jnew(jcid_MultipartRequestParams, jsize_MultipartRequestParams)
	_ = this
	MultipartRequestParams__init_1(this, p_request)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MultipartRequestParams__init_b_1(this int64, p_pageContext int64) int64 {
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	RequestParams__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MultipartRequestParams__initFields(this)
	jm_processMultipartRequest_1__hO(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParams__new_b_1(p_pageContext int64) int64 {
	MultipartRequestParams__clinit()
	var this int64 = jnew(jcid_MultipartRequestParams, jsize_MultipartRequestParams)
	_ = this
	MultipartRequestParams__init_b_1(this, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MultipartRequestParams__m_setSpecial_0(this int64) int64 {
	MultipartRequestParams__uset_special(this, 1)
	return 0
	return 0
}
func MultipartRequestParams__m_processMultipartRequest_1__pO(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	for {
		var l_specialRequest int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_specialRequest
		if (jexc != 0) {
			break
		}
		var l_multipartRequestList int64 = jm_getFileItemStreamList_1__hO(AbFileUploadFactory__s_getInstance_0(), l_request)
		_ = l_multipartRequestList
		if (jexc != 0) {
			break
		}
		if jt(jb((l_multipartRequestList != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(MultipartRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_f9e08384d907, "FileItem List Size: "), jr_strOfLong(jm_size_0(l_multipartRequestList))), this, jr_literal(&jls_52f2aff1e650, "processMultipartRequest()"))
				if (jexc != 0) {
					break
				}
			}
			var l_fileItemArray int64 = jm_toArray_0(l_multipartRequestList)
			_ = l_fileItemArray
			if (jexc != 0) {
				break
			}
			var l_size int64 = jr_alen(l_fileItemArray)
			_ = l_size
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N79135 bool = true
				_ = jfirst_N79135
				for {
					if (!jfirst_N79135) {
						l_index = ji((l_index + 1))
					}
					jfirst_N79135 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_fileItem int64 = jr_aget(l_fileItemArray, l_index)
					_ = l_fileItem
					if (jexc != 0) {
						break
					}
					var l_name int64 = jm_getName_0(l_fileItem)
					_ = l_name
					if (jexc != 0) {
						break
					}
					if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_name)) {
						jm_put_2__hUS(l_specialRequest, jm_getFieldName_0(l_fileItem), jm_getString_0(l_fileItem))
						if (jexc != 0) {
							break
						}
					} else {
						jm_put_2__hUO(l_specialRequest, jm_getFieldName_0(l_fileItem), l_fileItem)
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(MultipartRequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_9722021b2509, "Special Request Data: "), jm_toString_0(l_specialRequest)), this, jr_literal(&jls_52f2aff1e650, "processMultipartRequest()"))
				if (jexc != 0) {
					break
				}
			}
			jm_setSpecial_0(this)
			if (jexc != 0) {
				break
			}
			jm_setMap_1__hO(this, l_specialRequest)
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_InvalidContentTypeException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUEST(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(MultipartRequestParams__uget_logUtil(this), jr_literal(&jls_42b0a8b4e9b5, "Using Normal RequestParams"), this, jr_literal(&jls_52f2aff1e650, "processMultipartRequest()"))
			if (jexc != 0) {
				return 0
			}
		}
		RequestParams__m_setMap_1__hU(this, jm_getParameterMap_0(l_request))
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPREQUESTERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(MultipartRequestParams__uget_logUtil(this), jr_literal(&jls_6e14d5aa6615, "Should Not Occur"), this, jr_literal(&jls_52f2aff1e650, "processMultipartRequest()"))
			if (jexc != 0) {
				return 0
			}
		}
		RequestParams__m_setMap_1__hU(this, jm_getParameterMap_0(l_request))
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
func MultipartRequestParams__m_toHashMap_0(this int64) int64 {
	if jt(MultipartRequestParams__uget_special(this)) {
		return jm_getMap_0(this)
	} else {
		return RequestParams__m_toHashMap_0(this)
	}
	return 0
	return 0
}
var jls_f9e08384d907 int64 = 0
var jls_52f2aff1e650 int64 = 0
var jls_9722021b2509 int64 = 0
var jls_42b0a8b4e9b5 int64 = 0
var jls_6e14d5aa6615 int64 = 0

