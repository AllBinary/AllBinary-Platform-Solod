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
// jclass RequestParams extends Object
// jfield RequestParams logUtil commonStrings map KEY VALUE
var RequestParams__sinit int64 = 0
func RequestParams__clinit() int64 {
	if (RequestParams__sinit != 0) {
		return 0
	}
	RequestParams__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RequestParams__initFields(this int64) int64 {
	RequestParams__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RequestParams__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	RequestParams__uset_KEY(this, jr_literal(&jls_395494fed287, "Key: "))
	if (jexc != 0) {
		return 0
	}
	RequestParams__uset_VALUE(this, jr_literal(&jls_7f095bf18c67, " Value: "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestParams__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RequestParams__initFields(this)
	jm_putF_3__hSOS(RequestParams__uget_logUtil(this), jr_literal(&jls_f3956e52310f, "New RequestParams Size: 0"), this, jgetf_CONSTRUCTOR(RequestParams__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestParams__new_0() int64 {
	RequestParams__clinit()
	var this int64 = jnew(jcid_RequestParams, jsize_RequestParams)
	_ = this
	RequestParams__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RequestParams__init_1(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RequestParams__initFields(this)
	RequestParams__uset_map(this, jm_getParameterMap_0(l_request))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(RequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_fe46d860bc61, "RequestParams Size: "), jr_strOfLong(jm_size_0(jm_keySet_0(jm_getMap_0(this))))), this, jgetf_CONSTRUCTOR(RequestParams__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestParams__new_1(p_request int64) int64 {
	RequestParams__clinit()
	var this int64 = jnew(jcid_RequestParams, jsize_RequestParams)
	_ = this
	RequestParams__init_1(this, p_request)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RequestParams__init_b_1(this int64, p_pageContext int64) int64 {
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RequestParams__initFields(this)
	RequestParams__uset_map(this, jm_getParameterMap_0(jm_getRequest_0(l_pageContext)))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(RequestParams__uget_logUtil(this), jr_concat(jr_literal(&jls_394418001f00, "Request Params Size: "), jr_strOfLong(jm_size_0(jm_keySet_0(jm_getMap_0(this))))), this, jgetf_CONSTRUCTOR(RequestParams__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestParams__new_b_1(p_pageContext int64) int64 {
	RequestParams__clinit()
	var this int64 = jnew(jcid_RequestParams, jsize_RequestParams)
	_ = this
	RequestParams__init_b_1(this, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RequestParams__m_setMap_1__pO(this int64, p_map int64) int64 {
	var l_map int64 = p_map
	_ = l_map
	RequestParams__uset_map(this, l_map)
	return 0
	return 0
}
func RequestParams__m_getMap_0(this int64) int64 {
	return RequestParams__uget_map(this)
	return 0
	return 0
}
func RequestParams__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		var l_node int64 = jm_createElement_1__hS(l_document, RequestData__sget_REQUEST())
		_ = l_node
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_keys int64 = jm_keySet_0(RequestParams__uget_map(this))
		_ = l_keys
		if (jexc != 0) {
			break
		}
		var l_keyArray int64 = jm_toArray_0(l_keys)
		_ = l_keyArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_keyArray)
		_ = l_size
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N70374 bool = true
			_ = jfirst_N70374
			for {
				if (!jfirst_N70374) {
					l_i = ji((l_i + 1))
				}
				jfirst_N70374 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_key int64 = jr_aget(l_keyArray, l_i)
				_ = l_key
				if (jexc != 0) {
					break
				}
				var l_values int64 = jm_get_1__hS(RequestParams__uget_map(this), l_key)
				_ = l_values
				if (jexc != 0) {
					break
				}
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, RequestParams__uget_KEY(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_key)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, RequestParams__uget_VALUE(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_aget(l_values, 0))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(RequestParams__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_ea70aa049bec, "toXmlNode(document)"))
				if (jexc != 0) {
					break
				}
				jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_4__hOSOO(l_document, RequestData__sget_PARAMETER(), jr_newString1(l_key), jr_newString1(jr_aget(l_values, 0))))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(RequestParams__uget_logUtil(this), jgetf_EXCEPTION(RequestParams__uget_commonStrings(this)), this, jr_literal(&jls_ea70aa049bec, "toXmlNode(document)"), l_e)
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RequestParams__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_keys int64 = jm_keySet_0(RequestParams__uget_map(this))
	_ = l_keys
	if (jexc != 0) {
		return 0
	}
	var l_keyArray int64 = jm_toArray_0(l_keys)
	_ = l_keyArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_keyArray)
	_ = l_size
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N71326 bool = true
		_ = jfirst_N71326
		for {
			if (!jfirst_N71326) {
				l_i = ji((l_i + 1))
			}
			jfirst_N71326 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_key int64 = jr_aget(l_keyArray, l_i)
			_ = l_key
			if (jexc != 0) {
				break
			}
			var l_values int64 = jm_get_1__hS(RequestParams__uget_map(this), l_key)
			_ = l_values
			if (jexc != 0) {
				break
			}
			jm_put_2__hOO(l_hashMap, jr_newString1(l_key), jr_newString1(jr_aget(l_values, 0)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ed9bd84f658e, "RequestParams: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(RequestParams__uget_map(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4fbfebe02431, "\x0atoHashMap: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(RequestParams__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_07ac7199ab67, "toHashMap()"))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
var jls_395494fed287 int64 = 0
var jls_7f095bf18c67 int64 = 0
var jls_f3956e52310f int64 = 0
var jls_fe46d860bc61 int64 = 0
var jls_394418001f00 int64 = 0
var jls_ea70aa049bec int64 = 0
var jls_ed9bd84f658e int64 = 0
var jls_4fbfebe02431 int64 = 0
var jls_07ac7199ab67 int64 = 0

