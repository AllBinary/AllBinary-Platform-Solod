//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//   
// Generated Code Do Not Modify
// jpackage org.allbinary.data.resource

// jclass ResourceUtil extends Object
// jfield ResourceUtil logUtil path ext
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
    ResourceUtil__uset_path(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    ResourceUtil__uset_ext(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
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
        ResourceUtil__uset_path(this, l_path)
        ResourceUtil__uset_ext(this, l_ext)
    return 0
    return 0
}
func ResourceUtil__m_setClassLoader_1__pO(this int64, p_classLoader int64) int64 {
    var l_classLoader int64 = p_classLoader
    _ = l_classLoader
    return 0
    return 0
}
func ResourceUtil__m_getResourceAsStream_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        var l_inputStream int64 = jm_getResourceAsStreamAtStart_2__hSI(this, l_resource, 2)
        _ = l_inputStream
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_inputStream == 0)) {
            l_inputStream = jm_getResourceAsStreamAtStart_2__hSI(this, l_resource, 1)
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_inputStream == 0)) {
                jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_8ca32d204dfe, "Unable to obtain: ")), l_resource))))
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_inputStream
    return 0
    return 0
}
func ResourceUtil__m_getResourceAsStreamAtStart_2__pSI(this int64, p_resource int64, p_startIndex int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
    var l_startIndex int64 = p_startIndex
    _ = l_startIndex
        var l_inputStream int64 = FileInputStream__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), ResourceUtil__uget_path(this)), l_resource), ResourceUtil__uget_ext(this))))
        _ = l_inputStream
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_inputStream != 0)) {
            var l_byteArray int64 = jr_newArray(jm_available_0(l_inputStream))
            _ = l_byteArray
            if (jexc != 0) {
    return 0
    }
            jm_getByteArray_3__hOOA(StreamUtil__s_getInstance_0(), l_inputStream, ByteArrayOutputStream__new_0(), l_byteArray)
            if (jexc != 0) {
    return 0
    }
            return ByteArrayInputStream__new_1(l_byteArray)
        }
        return l_inputStream
    return 0
    return 0
}
func ResourceUtil__m_addResource_2__pSO(this int64, p_resource int64, p_value int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
    var l_value int64 = p_value
    _ = l_value
    return 0
    return 0
}
var jls_8ca32d204dfe int64 = 0

