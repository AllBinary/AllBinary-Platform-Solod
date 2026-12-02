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
// jpackage org.allbinary.logic.communication.http
// jclass AcceptableResponseGenerator extends Object
// jfield AcceptableResponseGenerator logUtil
var AcceptableResponseGenerator__sinit int64 = 0
var AcceptableResponseGenerator__sv_instance int64 = 0
func AcceptableResponseGenerator__sget_instance() int64 {
	AcceptableResponseGenerator__clinit()
	return AcceptableResponseGenerator__sv_instance
	return 0
}
func AcceptableResponseGenerator__sset_instance(v int64) int64 {
	AcceptableResponseGenerator__clinit()
	AcceptableResponseGenerator__sv_instance = v
	return v
	return 0
}
func AcceptableResponseGenerator__clinit() int64 {
	if (AcceptableResponseGenerator__sinit != 0) {
		return 0
	}
	AcceptableResponseGenerator__sinit = 1
	Object__clinit()
	AcceptableResponseGenerator__sv_instance = AcceptableResponseGenerator__new_0()
	return 0
	return 0
}
func AcceptableResponseGenerator__initFields(this int64) int64 {
	AcceptableResponseGenerator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AcceptableResponseGenerator__s_getInstance_0() int64 {
	AcceptableResponseGenerator__clinit()
	return AcceptableResponseGenerator__sget_instance()
	return 0
	return 0
}
func AcceptableResponseGenerator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AcceptableResponseGenerator__initFields(this)
	return 0
	return 0
}
func AcceptableResponseGenerator__new_0() int64 {
	AcceptableResponseGenerator__clinit()
	var this int64 = jnew(jcid_AcceptableResponseGenerator, jsize_AcceptableResponseGenerator)
	_ = this
	AcceptableResponseGenerator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AcceptableResponseGenerator__m_get_1__pO(this int64, p_httpServletRequest int64) int64 {
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	for {
		var l_acceptableResponseUtil int64 = AcceptableResponseUtil__s_getInstance_0()
		_ = l_acceptableResponseUtil
		if (jexc != 0) {
			break
		}
		var l_acceptable int64 = jm_getHeader_1__hS(l_httpServletRequest, jr_literal(&jls_e3633853b46d, "accept"))
		_ = l_acceptable
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_getTagName_1__hI(l_acceptableResponseUtil, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTP(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AcceptableResponseGenerator__uget_logUtil(this), jr_concat(jr_literal(&jls_7da5ac77fdf5, "Request Type: "), l_acceptable), this, jgetf_GET(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((l_acceptable != 0))) {
			var l_size int64 = jm_size_0(l_acceptableResponseUtil)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N68742 bool = true
				_ = jfirst_N68742
				for {
					if (!jfirst_N68742) {
						l_index = ji((l_index + 1))
					}
					jfirst_N68742 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					if jt(jb((jm_compareTo_1__hU(l_acceptable, jm_get_1__hI(l_acceptableResponseUtil, l_index)) == 0))) {
						l_result = jm_getTagName_1__hI(l_acceptableResponseUtil, l_index)
						if (jexc != 0) {
							break
						}
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTP(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AcceptableResponseGenerator__uget_logUtil(this), jr_concat(jr_literal(&jls_257b5f224e3e, "Response Type: "), l_result), this, jgetf_GET(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_HTTPERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AcceptableResponseGenerator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_GET(l_commonStrings), l_e)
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
var jls_e3633853b46d int64 = 0
var jls_7da5ac77fdf5 int64 = 0
var jls_257b5f224e3e int64 = 0

