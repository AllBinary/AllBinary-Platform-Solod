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

// jclass KeylessBasicArrayListCache extends IndexedBasicArrayListCache
// jfield KeylessBasicArrayListCache logUtil basicArrayListUtil
var KeylessBasicArrayListCache__sinit int64 = 0
func KeylessBasicArrayListCache__clinit() int64 {
    if (KeylessBasicArrayListCache__sinit != 0) {
        return 0
    }
    KeylessBasicArrayListCache__sinit = 1
    IndexedBasicArrayListCache__clinit()
    return 0
    return 0
}
func KeylessBasicArrayListCache__initFields(this int64) int64 {
    KeylessBasicArrayListCache__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    KeylessBasicArrayListCache__uset_basicArrayListUtil(this, BasicArrayListUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func KeylessBasicArrayListCache__init_0(this int64) int64 {
    IndexedBasicArrayListCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    KeylessBasicArrayListCache__initFields(this)
    return 0
    return 0
}
func KeylessBasicArrayListCache__new_0() int64 {
    KeylessBasicArrayListCache__clinit()
    var this int64 = jnew(jcid_KeylessBasicArrayListCache, jsize_KeylessBasicArrayListCache)
    _ = this
    KeylessBasicArrayListCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func KeylessBasicArrayListCache__m_get_0(this int64) int64 {
        for {
            if jt(jb(KeylessBasicArrayListCache__uget_index(this) >= jm_size_0(KeylessBasicArrayListCache__uget_list(this)))) {
                jm_addDefault_0(this)
                if (jexc != 0) {
    break
    }
            }
            var l_list int64 = jm_getAt_1__hU(this, ji(KeylessBasicArrayListCache__uset_index(this, ji(KeylessBasicArrayListCache__uget_index(this) + 1)) - 1))
            _ = l_list
            if (jexc != 0) {
    break
    }
            return l_list
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(KeylessBasicArrayListCache__uget_logUtil(this), jgetf_EXCEPTION(KeylessBasicArrayListCache__uget_commonStrings(this)), this, jgetf_GET(KeylessBasicArrayListCache__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
            return jm_getImmutableInstance_0(KeylessBasicArrayListCache__uget_basicArrayListUtil(this))
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func KeylessBasicArrayListCache__m_clear_0(this int64) int64 {
        IndexedBasicArrayListCache__m_clear_0(this)
        if (jexc != 0) {
    return 0
    }
        var l_basicArrayList int64 = 0
        _ = l_basicArrayList
        {
            var l_index int64 = ji(jm_size_0(KeylessBasicArrayListCache__uget_list(this)) - 1)
        _ = l_index
            var jfirst_N68422 bool = true
_ = jfirst_N68422
            for {
                if (!jfirst_N68422) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68422 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_basicArrayList = (jr_aget(jgetf_objectArray(KeylessBasicArrayListCache__uget_list(this)), l_index))
            if (jexc != 0) {
    break
    }
            jm_clear_0(l_basicArrayList)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func KeylessBasicArrayListCache__m_log_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_28c20a054579, "S: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(KeylessBasicArrayListCache__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        var l_S_LABEL int64 = jr_literal(&jls_f79c60e4426d, " s: ")
        _ = l_S_LABEL
        var l_basicArrayList int64 = 0
        _ = l_basicArrayList
        {
            var l_index int64 = ji(jm_size_0(KeylessBasicArrayListCache__uget_list(this)) - 1)
        _ = l_index
            var jfirst_N68816 bool = true
_ = jfirst_N68816
            for {
                if (!jfirst_N68816) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N68816 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_append_1__hS(l_stringBuffer, l_S_LABEL)
            if (jexc != 0) {
    break
    }
            l_basicArrayList = (jr_aget(jgetf_objectArray(KeylessBasicArrayListCache__uget_list(this)), l_index))
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_basicArrayList))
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
var jls_28c20a054579 int64 = 0
var jls_f79c60e4426d int64 = 0

