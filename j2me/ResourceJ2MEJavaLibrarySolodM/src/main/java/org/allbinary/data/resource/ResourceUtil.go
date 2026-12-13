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
// jfield ResourceUtil logUtil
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
func ResourceUtil__m_getResourceAsStream_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        var l_inputStream int64 = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resource)
        _ = l_inputStream
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_inputStream == 0)) {
            l_inputStream = jm_getResourceAsStreamAtStart_2__hSI(this, l_resource, 2)
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_inputStream == 0)) {
                l_inputStream = jm_getResourceAsStreamAtStart_2__hSI(this, l_resource, 1)
                if (jexc != 0) {
    return 0
    }
                if jt(jb(l_inputStream == 0)) {
                    var l_stringMaker int64 = StringMaker__new_0()
                    _ = l_stringMaker
                    if (jexc != 0) {
    return 0
    }
                    var l_index int64 = String__m_lastIndexOfChar_1(l_resource, 47)
                    _ = l_index
                    if (jexc != 0) {
    return 0
    }
                    var l_resourcePath int64 = jm_substring_1__hI(l_resource, ji(l_index + 1))
                    _ = l_resourcePath
                    if (jexc != 0) {
    return 0
    }
                    l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                    if (jexc != 0) {
    return 0
    }
                    if jt(jb(l_inputStream == 0)) {
                        l_resourcePath = jm_substring_1__hI(l_resource, l_index)
                        if (jexc != 0) {
    return 0
    }
                        l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                        if (jexc != 0) {
    return 0
    }
                        if jt(jb(l_inputStream == 0)) {
                            var l_RES int64 = jr_literal(&jls_3855b72c444e, "res")
                            _ = l_RES
                            l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_RES), jm_substring_1__hI(l_resource, l_index)))
                            if (jexc != 0) {
    return 0
    }
                            l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                            if (jexc != 0) {
    return 0
    }
                            if jt(jb(l_inputStream == 0)) {
                                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                if (jexc != 0) {
    return 0
    }
                                l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jr_literal(&jls_bc35ab27cca2, "/")), l_RES), jm_substring_1__hI(l_resource, l_index)))
                                if (jexc != 0) {
    return 0
    }
                                l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                                if (jexc != 0) {
    return 0
    }
                                var l_COLON int64 = jgetf_COLON(CommonSeps__s_getInstance_0())
                                _ = l_COLON
                                if (jexc != 0) {
    return 0
    }
                                if jt(jb(l_inputStream == 0)) {
                                    jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                    if (jexc != 0) {
    return 0
    }
                                    l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_RES), l_COLON), jm_substring_1__hI(l_resource, l_index)))
                                    if (jexc != 0) {
    return 0
    }
                                    l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                                    if (jexc != 0) {
    return 0
    }
                                    if jt(jb(l_inputStream == 0)) {
                                        jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                        if (jexc != 0) {
    return 0
    }
                                        l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_RES), l_COLON), jm_substring_1__hI(l_resource, ji(l_index + 1))))
                                        if (jexc != 0) {
    return 0
    }
                                        l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                                        if (jexc != 0) {
    return 0
    }
                                        if jt(jb(l_inputStream == 0)) {
                                            var l_RESOURCE_STRING int64 = jr_literal(&jls_4060ca91099c, "resource")
                                            _ = l_RESOURCE_STRING
                                            jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                            if (jexc != 0) {
    return 0
    }
                                            l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_RESOURCE_STRING), l_COLON), jm_substring_1__hI(l_resource, l_index)))
                                            if (jexc != 0) {
    return 0
    }
                                            l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                                            if (jexc != 0) {
    return 0
    }
                                            if jt(jb(l_inputStream == 0)) {
                                                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                                if (jexc != 0) {
    return 0
    }
                                                l_resourcePath = jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_RESOURCE_STRING), l_COLON), jm_substring_1__hI(l_resource, ji(l_index + 1))))
                                                if (jexc != 0) {
    return 0
    }
                                                l_inputStream = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
                                                if (jexc != 0) {
    return 0
    }
                                                if jt(jb(l_inputStream == 0)) {
                                                    jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                                                    if (jexc != 0) {
    return 0
    }
                                                    jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jr_literal(&jls_8ca32d204dfe, "Unable to obtain: ")), l_resource))))
                                                    if (jexc != 0) {
    return 0
    }
                                                }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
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
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_indexOf_1__hS(l_resource, jgetf_COLON(CommonSeps__s_getInstance_0()))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        var l_resourcePath int64 = jm_substring_1__hI(l_resource, ji(l_index + l_startIndex))
        _ = l_resourcePath
        if (jexc != 0) {
    return 0
    }
        var l_inputStream int64 = jm_getResourceAsStream_1__hS(jr_classNameOf(l_resource), l_resourcePath)
        _ = l_inputStream
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_inputStream != 0)) {
            return l_inputStream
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
var jls_5807f7f83d49 int64 = 0
var jls_3855b72c444e int64 = 0
var jls_bc35ab27cca2 int64 = 0
var jls_4060ca91099c int64 = 0
var jls_8ca32d204dfe int64 = 0

