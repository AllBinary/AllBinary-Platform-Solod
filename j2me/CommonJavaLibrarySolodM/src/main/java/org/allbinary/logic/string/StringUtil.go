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
// jpackage org.allbinary.logic.string

// jclass StringUtil extends Object
// jfield StringUtil INIT_STRING NULL_STRING EMPTY_STRING ONE_EMPTY_STRING_ARRAY ONE_EMPTY_STRING_ARRAY_OF_ARRAYS stringArray
var StringUtil__sinit int64 = 0
var StringUtil__sv_instance int64 = 0
func StringUtil__sget_instance() int64 {
    StringUtil__clinit()
    return StringUtil__sv_instance
    return 0
}
func StringUtil__sset_instance(v int64) int64 {
    StringUtil__clinit()
    StringUtil__sv_instance = v
    return v
    return 0
}
func StringUtil__clinit() int64 {
    if (StringUtil__sinit != 0) {
        return 0
    }
    StringUtil__sinit = 1
    Object__clinit()
    StringUtil__sv_instance = StringUtil__new_0()
    return 0
    return 0
}
func StringUtil__initFields(this int64) int64 {
    StringUtil__uset_INIT_STRING(this, jr_newString1(jr_literal(&jls_9d4568c009d2, "")))
    if (jexc != 0) {
        return 0
    }
    StringUtil__uset_NULL_STRING(this, jr_literal(&jls_9b41ef67651c, "null"))
    if (jexc != 0) {
        return 0
    }
    StringUtil__uset_EMPTY_STRING(this, jr_literal(&jls_9d4568c009d2, ""))
    if (jexc != 0) {
        return 0
    }
    StringUtil__uset_ONE_EMPTY_STRING_ARRAY(this, jr_aput(jr_newArray(1), 0, StringUtil__uget_EMPTY_STRING(this)))
    if (jexc != 0) {
        return 0
    }
    StringUtil__uset_ONE_EMPTY_STRING_ARRAY_OF_ARRAYS(this, jr_newArray2(0, 0))
    if (jexc != 0) {
        return 0
    }
    StringUtil__uset_stringArray(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func StringUtil__s_getInstance_0() int64 {
    StringUtil__clinit()
        return StringUtil__sget_instance()
    return 0
    return 0
}
func StringUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StringUtil__initFields(this)
    return 0
    return 0
}
func StringUtil__new_0() int64 {
    StringUtil__clinit()
    var this int64 = jnew(jcid_StringUtil, jsize_StringUtil)
    _ = this
    StringUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StringUtil__m_getNonNull_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        return l_string
    return 0
    return 0
}
func StringUtil__m_getArrayInstance_0(this int64) int64 {
        return StringUtil__uget_stringArray(this)
    return 0
    return 0
}
func StringUtil__m_count_2__pSC(this int64, p_string int64, p_aChar int64) int64 {
    var l_string int64 = p_string
    _ = l_string
    var l_aChar int64 = p_aChar
    _ = l_aChar
        var l_count int64 = 0
        _ = l_count
        var l_size int64 = jm_length_0(l_string)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66891 bool = true
_ = jfirst_N66891
            for {
                if (!jfirst_N66891) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66891 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jm_charAt_1__hI(l_string, l_index) == l_aChar)) {
                l_count = ji(l_count + 1)
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_count
    return 0
    return 0
}
func StringUtil__m_toString_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        if jt(jb(l_anyType != 0)) {
            return jm_toString_0(l_anyType)
        } else {
            return StringUtil__uget_NULL_STRING(this)
        }
    return 0
    return 0
}
var jls_9d4568c009d2 int64 = 0
var jls_9b41ef67651c int64 = 0

