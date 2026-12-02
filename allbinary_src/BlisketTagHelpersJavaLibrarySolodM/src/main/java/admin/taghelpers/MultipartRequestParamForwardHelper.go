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
// jpackage admin.taghelpers
// jclass MultipartRequestParamForwardHelper extends Object
// jfield MultipartRequestParamForwardHelper logUtil pageContext requestMapInterface page command paramVector
var MultipartRequestParamForwardHelper__sinit int64 = 0
func MultipartRequestParamForwardHelper__clinit() int64 {
	if (MultipartRequestParamForwardHelper__sinit != 0) {
		return 0
	}
	MultipartRequestParamForwardHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MultipartRequestParamForwardHelper__initFields(this int64) int64 {
	MultipartRequestParamForwardHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParamForwardHelper__init_5(this int64, p_parentHelperTag int64, p_page int64, p_command int64, p_paramVector int64, p_pageContext int64) int64 {
	var l_parentHelperTag int64 = p_parentHelperTag
	_ = l_parentHelperTag
	var l_page int64 = p_page
	_ = l_page
	var l_command int64 = p_command
	_ = l_command
	var l_paramVector int64 = p_paramVector
	_ = l_paramVector
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MultipartRequestParamForwardHelper__initFields(this)
	MultipartRequestParamForwardHelper__uset_pageContext(this, l_pageContext)
	MultipartRequestParamForwardHelper__uset_page(this, l_page)
	MultipartRequestParamForwardHelper__uset_command(this, l_command)
	MultipartRequestParamForwardHelper__uset_paramVector(this, l_paramVector)
	MultipartRequestParamForwardHelper__uset_requestMapInterface(this, jm_getRequestMapInterface_1__hO(InventoryItemViewParentTagHelper__s_getInstance_0(), l_parentHelperTag))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParamForwardHelper__new_5(p_parentHelperTag int64, p_page int64, p_command int64, p_paramVector int64, p_pageContext int64) int64 {
	MultipartRequestParamForwardHelper__clinit()
	var this int64 = jnew(jcid_MultipartRequestParamForwardHelper, jsize_MultipartRequestParamForwardHelper)
	_ = this
	MultipartRequestParamForwardHelper__init_5(this, p_parentHelperTag, p_page, p_command, p_paramVector, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MultipartRequestParamForwardHelper__m_forward_0(this int64) int64 {
	for {
		if jt(jm_shouldForward_0(this)) {
			var l_params int64 = jm_getParams_0(this)
			_ = l_params
			if (jexc != 0) {
				break
			}
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, MultipartRequestParamForwardHelper__uget_page(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_params)
			if (jexc != 0) {
				break
			}
			jm_forward_1__hS(MultipartRequestParamForwardHelper__uget_pageContext(this), jm_toString_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(MultipartRequestParamForwardHelper__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_729d99c9740d, "forward()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MultipartRequestParamForwardHelper__m_getParams_0(this int64) int64 {
	var l_commonSeps int64 = CommonSeps__s_getInstance_0()
	_ = l_commonSeps
	if (jexc != 0) {
		return 0
	}
	var l_AMP int64 = jgetf_AMPERSAND(l_commonSeps)
	_ = l_AMP
	var l_QUESTION int64 = jgetf_QUESTION(l_commonSeps)
	_ = l_QUESTION
	var l_EQUALS int64 = jgetf_EQUALS(l_commonSeps)
	_ = l_EQUALS
	var l_hashMap int64 = jm_getRequestHashMap_0(MultipartRequestParamForwardHelper__uget_requestMapInterface(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(MultipartRequestParamForwardHelper__uget_paramVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71143 bool = true
		_ = jfirst_N71143
		for {
			if (!jfirst_N71143) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71143 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_key int64 = jm_get_1__hI(MultipartRequestParamForwardHelper__uget_paramVector(this), l_index)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(l_hashMap, l_key)
			_ = l_value
			if (jexc != 0) {
				break
			}
			if jt(jb((l_index != 0))) {
				jm_append_1__hS(l_stringBuffer, l_AMP)
				if (jexc != 0) {
					break
				}
			} else {
				jm_append_1__hS(l_stringBuffer, l_QUESTION)
				if (jexc != 0) {
					break
				}
			}
			jm_append_1__hS(l_stringBuffer, l_key)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_EQUALS)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_value)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func MultipartRequestParamForwardHelper__m_shouldForward_0(this int64) int64 {
	var l_hashMap int64 = jm_getRequestHashMap_0(MultipartRequestParamForwardHelper__uget_requestMapInterface(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_requestCommand int64 = jm_get_1__hS(l_hashMap, GLOBALS2__sget_ADMINCOMMAND())
	_ = l_requestCommand
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), MultipartRequestParamForwardHelper__uget_command(this))) || jt((jb((jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_requestCommand))) && jt(jb((jm_compareTo_1__hS(MultipartRequestParamForwardHelper__uget_command(this), l_requestCommand) == 0)))))))))) {
		return 1
	}
	return 0
	return 0
	return 0
}
var jls_729d99c9740d int64 = 0

