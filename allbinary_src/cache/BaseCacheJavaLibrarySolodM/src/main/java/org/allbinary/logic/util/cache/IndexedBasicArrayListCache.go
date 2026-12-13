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
// jpackage org.allbinary.logic.util.cache

// jclass IndexedBasicArrayListCache extends BaseBasicArrayListCache implements CacheInterface
// jfield IndexedBasicArrayListCache commonStrings size index
var IndexedBasicArrayListCache__sinit int64 = 0
func IndexedBasicArrayListCache__clinit() int64 {
    if (IndexedBasicArrayListCache__sinit != 0) {
        return 0
    }
    IndexedBasicArrayListCache__sinit = 1
    BaseBasicArrayListCache__clinit()
    return 0
    return 0
}
func IndexedBasicArrayListCache__initFields(this int64) int64 {
    IndexedBasicArrayListCache__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    IndexedBasicArrayListCache__uset_size(this, 0)
    if (jexc != 0) {
        return 0
    }
    IndexedBasicArrayListCache__uset_index(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func IndexedBasicArrayListCache__s_createCache_1__pI(p_size int64) int64 {
    IndexedBasicArrayListCache__clinit()
    var l_size int64 = p_size
    _ = l_size
        var l_indexedBasicArrayListCache int64 = IndexedBasicArrayListCache__new_0()
        _ = l_indexedBasicArrayListCache
        if (jexc != 0) {
    return 0
    }
        jm_init_1__hI(l_indexedBasicArrayListCache, l_size)
        if (jexc != 0) {
    return 0
    }
        return l_indexedBasicArrayListCache
    return 0
    return 0
}
func IndexedBasicArrayListCache__init_0(this int64) int64 {
    BaseBasicArrayListCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    IndexedBasicArrayListCache__initFields(this)
    return 0
    return 0
}
func IndexedBasicArrayListCache__new_0() int64 {
    IndexedBasicArrayListCache__clinit()
    var this int64 = jnew(jcid_IndexedBasicArrayListCache, jsize_IndexedBasicArrayListCache)
    _ = this
    IndexedBasicArrayListCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func IndexedBasicArrayListCache__m_init_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        if jt(jb(IndexedBasicArrayListCache__uget_size(this) < l_size)) {
            jm_ensureCapacity_1__hI(IndexedBasicArrayListCache__uget_list(this), l_size)
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = ji(l_size - 1)
            _ = l_index
                var jfirst_N67157 bool = true
_ = jfirst_N67157
                for {
                    if (!jfirst_N67157) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N67157 = false
                    if (!jt(jb(l_index >= IndexedBasicArrayListCache__uget_size(this)))) {
                        break
                    }
                jm_addDefault_0(this)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
            IndexedBasicArrayListCache__uset_size(this, l_size)
        }
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_getAt_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        return jr_aget(jgetf_objectArray(IndexedBasicArrayListCache__uget_list(this)), l_index)
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_addDefault_0(this int64) int64 {
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_addObject_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_add_1__hO__xAny(IndexedBasicArrayListCache__uget_list(this), l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_add_1__pO(this int64, p_cacheableInterface int64) int64 {
    var l_cacheableInterface int64 = p_cacheableInterface
    _ = l_cacheableInterface
        jm_add_1__hO__xCacheableInterface(IndexedBasicArrayListCache__uget_list(this), l_cacheableInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_addArray_1__pA(this int64, p_cacheableInterfaces int64) int64 {
    var l_cacheableInterfaces int64 = p_cacheableInterfaces
    _ = l_cacheableInterfaces
        jthrow(Exception__new_1(jr_literal(&jls_612ca5cbf3c3, "No Imple")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func IndexedBasicArrayListCache__m_clear_0(this int64) int64 {
        IndexedBasicArrayListCache__uset_index(this, 0)
    return 0
    return 0
}
var jls_612ca5cbf3c3 int64 = 0

