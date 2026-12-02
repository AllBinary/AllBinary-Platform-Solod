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
// jpackage org.allbinary.data.resource
// jclass ResourceUtil extends Object
// jfield ResourceUtil logUtil context resources hashMap
var ResourceUtil__sinit int64 = 0
var ResourceUtil__sv_instance int64 = 0
func ResourceUtil__sget_instance() int64 {
	ResourceUtil__clinit()
	return ResourceUtil__sv_instance
	return 0
}
func ResourceUtil__sset_instance(v int64) int64 {
	ResourceUtil__clinit()
	ResourceUtil__sv_instance = v
	return v
	return 0
}
func ResourceUtil__clinit() int64 {
	if (ResourceUtil__sinit != 0) {
		return 0
	}
	ResourceUtil__sinit = 1
	Object__clinit()
	ResourceUtil__sv_instance = ResourceUtil__new_0()
	return 0
	return 0
}
func ResourceUtil__initFields(this int64) int64 {
	ResourceUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ResourceUtil__uset_context(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	ResourceUtil__uset_resources(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	ResourceUtil__uset_hashMap(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ResourceUtil__s_getInstance_0() int64 {
	ResourceUtil__clinit()
	return ResourceUtil__sget_instance()
	return 0
	return 0
}
func ResourceUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ResourceUtil__initFields(this)
	return 0
	return 0
}
func ResourceUtil__new_0() int64 {
	ResourceUtil__clinit()
	var this int64 = jnew(jcid_ResourceUtil, jsize_ResourceUtil)
	_ = this
	ResourceUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ResourceUtil__m_setLoadingPaths_2__pSS(this int64, p_path int64, p_ext int64) int64 {
	var l_path int64 = p_path
	_ = l_path
	var l_ext int64 = p_ext
	_ = l_ext
	jm_putF_3__hSOS(ResourceUtil__uget_logUtil(this), jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0()), this, jr_literal(&jls_5807f7f83d49, "setLoadingPaths"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ResourceUtil__m_getContext_0(this int64) int64 {
	return ResourceUtil__uget_context(this)
	return 0
	return 0
}
func ResourceUtil__m_setContextFromActivity_1__pO(this int64, p_activity int64) int64 {
	var l_activity int64 = p_activity
	_ = l_activity
	ResourceUtil__uset_context(this, l_activity)
	return 0
	return 0
}
func ResourceUtil__m_setContext_1__pO(this int64, p_aContext int64) int64 {
	var l_aContext int64 = p_aContext
	_ = l_aContext
	ResourceUtil__uset_context(this, l_aContext)
	return 0
	return 0
}
func ResourceUtil__m_getResourceId_1__pS(this int64, p_resource int64) int64 {
	var l_resource int64 = p_resource
	_ = l_resource
	var l_value int64 = jm_get_1__hS(ResourceUtil__uget_hashMap(this), l_resource)
	_ = l_value
	if (jexc != 0) {
		return 0
	}
	if jt(jb((DebugFactory__s_getInstance_0() != NoDebug__s_getInstance_0()))) {
		PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_resource), jgetf_COLON(CommonSeps__s_getInstance_0())), jm_toString_0(l_value))), this, jr_literal(&jls_7ef3d32a7607, "getResourceId"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_value
	return 0
	return 0
}
func ResourceUtil__m_addResource_2__pSO(this int64, p_resource int64, p_value int64) int64 {
	var l_resource int64 = p_resource
	_ = l_resource
	var l_value int64 = p_value
	_ = l_value
	if jt(jb((DebugFactory__s_getInstance_0() != NoDebug__s_getInstance_0()))) {
		PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_resource), jgetf_COLON(CommonSeps__s_getInstance_0())), jm_toString_0(l_value))), this, jr_literal(&jls_08b191a0ea55, "addResource"))
		if (jexc != 0) {
			return 0
		}
		if jt(jm_containsDuplicate_2__hSO(this, l_resource, l_value)) {
			ForcedLogUtil__s_log_2__hSO(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_f4f6b4dbba0b, "Found Duplicate Resource: ")), l_resource)), this)
			if (jexc != 0) {
				return 0
			}
		}
	}
	jm_put_2__hSO(ResourceUtil__uget_hashMap(this), l_resource, l_value)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ResourceUtil__m_containsDuplicate_2__pSO(this int64, p_resource int64, p_value int64) int64 {
	var l_resource int64 = p_resource
	_ = l_resource
	var l_value int64 = p_value
	_ = l_value
	var l_objectArray int64 = jm_getKeysAsArray_1__hO(HashtableUtil__s_getInstance_0(), ResourceUtil__uget_hashMap(this))
	_ = l_objectArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = jr_alen(l_objectArray)
		_ = l_index
		var jfirst_N72382 bool = true
		_ = jfirst_N72382
		for {
			jfirst_N72382 = false
			if (!jt(jb((jr_predec(&l_index) >= 0)))) {
				break
			}
			var l_integer int64 = jm_get_1__hO(ResourceUtil__uget_hashMap(this), jr_aget(l_objectArray, l_index))
			_ = l_integer
			if (jexc != 0) {
				break
			}
			if jt(jb((l_resource != jr_aget(l_objectArray, l_index)))) {
				if jt(jb((l_value != l_integer))) {
					if jt(jb((jm_intValue_0(l_value) == jm_intValue_0(l_integer)))) {
						return 1
					}
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func ResourceUtil__m_setResources_1__pO(this int64, p_resources int64) int64 {
	var l_resources int64 = p_resources
	_ = l_resources
	jm_putF_3__hSOS(ResourceUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_69b6ba64ccab, "Resource Loader: ")), jr_classNameOf(l_resources))), this, jr_literal(&jls_aecf9a025bb9, "setResources"))
	if (jexc != 0) {
		return 0
	}
	ResourceUtil__uset_resources(this, l_resources)
	return 0
	return 0
}
func ResourceUtil__m_getResourceAsStream_1__pS(this int64, p_resource int64) int64 {
	var l_resource int64 = p_resource
	_ = l_resource
	var l_integer int64 = jm_get_1__hS(ResourceUtil__uget_hashMap(this), l_resource)
	_ = l_integer
	if (jexc != 0) {
		return 0
	}
	var l_id int64 = jm_intValue_0(l_integer)
	_ = l_id
	if (jexc != 0) {
		return 0
	}
	var l_resources int64 = (ResourceUtil__uget_resources(this))
	_ = l_resources
	var l_inputStream int64 = jm_openRawResource_1__hI(l_resources, l_id)
	_ = l_inputStream
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_inputStream != 0))) {
		return l_inputStream
	}
	return l_inputStream
	return 0
	return 0
}
var jls_5807f7f83d49 int64 = 0
var jls_7ef3d32a7607 int64 = 0
var jls_08b191a0ea55 int64 = 0
var jls_f4f6b4dbba0b int64 = 0
var jls_69b6ba64ccab int64 = 0
var jls_aecf9a025bb9 int64 = 0

