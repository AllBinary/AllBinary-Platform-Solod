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
// jclass HttpRequestUtil extends Object
var HttpRequestUtil__sinit int64 = 0
var HttpRequestUtil__sv_instance int64 = 0
func HttpRequestUtil__sget_instance() int64 {
	HttpRequestUtil__clinit()
	return HttpRequestUtil__sv_instance
	return 0
}
func HttpRequestUtil__sset_instance(v int64) int64 {
	HttpRequestUtil__clinit()
	HttpRequestUtil__sv_instance = v
	return v
	return 0
}
func HttpRequestUtil__clinit() int64 {
	if (HttpRequestUtil__sinit != 0) {
		return 0
	}
	HttpRequestUtil__sinit = 1
	Object__clinit()
	HttpRequestUtil__sv_instance = HttpRequestUtil__new_0()
	return 0
	return 0
}
func HttpRequestUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func HttpRequestUtil__s_getInstance_0() int64 {
	HttpRequestUtil__clinit()
	return HttpRequestUtil__sget_instance()
	return 0
	return 0
}
func HttpRequestUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	HttpRequestUtil__initFields(this)
	return 0
	return 0
}
func HttpRequestUtil__new_0() int64 {
	HttpRequestUtil__clinit()
	var this int64 = jnew(jcid_HttpRequestUtil, jsize_HttpRequestUtil)
	_ = this
	HttpRequestUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func HttpRequestUtil__m_getLastSeparatorIndex_1__pS(this int64, p_requestPath int64) int64 {
	var l_requestPath int64 = p_requestPath
	_ = l_requestPath
	var l_beginIndex int64 = jm_lastIndexOf_1__hS(l_requestPath, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	_ = l_beginIndex
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_beginIndex < 0))) {
		l_beginIndex = jm_lastIndexOf_1__hS(l_requestPath, jr_literal(&jls_6ed588b9846e, "\\"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_beginIndex
	return 0
	return 0
}
func HttpRequestUtil__m_generateFileName_1__pS(this int64, p_requestPath int64) int64 {
	var l_requestPath int64 = p_requestPath
	_ = l_requestPath
	var l_beginIndex int64 = jm_getLastSeparatorIndex_1__hS(this, l_requestPath)
	_ = l_beginIndex
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_beginIndex < 0))) {
		return l_requestPath
	} else {
		return jm_substring_1__hI(l_requestPath, ji((l_beginIndex + 1)))
	}
	return 0
	return 0
}
var jls_6ed588b9846e int64 = 0

