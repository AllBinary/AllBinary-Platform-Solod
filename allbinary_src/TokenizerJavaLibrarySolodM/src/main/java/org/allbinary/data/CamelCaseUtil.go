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
// jpackage org.allbinary.data

// jclass CamelCaseUtil extends Object
// jfield CamelCaseUtil commonSeps
var CamelCaseUtil__sinit int64 = 0
var CamelCaseUtil__sv_instance int64 = 0
func CamelCaseUtil__sget_instance() int64 {
    CamelCaseUtil__clinit()
    return CamelCaseUtil__sv_instance
    return 0
}
func CamelCaseUtil__sset_instance(v int64) int64 {
    CamelCaseUtil__clinit()
    CamelCaseUtil__sv_instance = v
    return v
    return 0
}
func CamelCaseUtil__clinit() int64 {
    if (CamelCaseUtil__sinit != 0) {
        return 0
    }
    CamelCaseUtil__sinit = 1
    Object__clinit()
    CamelCaseUtil__sv_instance = CamelCaseUtil__new_0()
    return 0
    return 0
}
func CamelCaseUtil__initFields(this int64) int64 {
    CamelCaseUtil__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CamelCaseUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CamelCaseUtil__initFields(this)
    return 0
}
func CamelCaseUtil__new_0() int64 {
    CamelCaseUtil__clinit()
    var this int64 = jnew(jcid_CamelCaseUtil, jsize_CamelCaseUtil)
    _ = this
    CamelCaseUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CamelCaseUtil__s_getInstance_0() int64 {
    CamelCaseUtil__clinit()
        return CamelCaseUtil__sget_instance()
    return 0
    return 0
}
func CamelCaseUtil__m_getAsCamelCase_2__pSO(this int64, p_string int64, p_stringBuilder int64) int64 {
    var l_string int64 = p_string
    _ = l_string
    var l_stringBuilder int64 = p_stringBuilder
    _ = l_stringBuilder
        var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
        _ = l_stringValidationUtil
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuilder, 0, jm_length_0(l_stringBuilder))
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_tokenizer int64 = Tokenizer__new_1(jgetf_UNDERSCORE(CamelCaseUtil__uget_commonSeps(this)))
        _ = l_tokenizer
        if (jexc != 0) {
    return 0
    }
        jm_getTokensFromString_2__hSO__xString_BasicArrayList(l_tokenizer, l_string, l_list)
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_word int64 = 0
        _ = l_word
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N68086 bool = true
_ = jfirst_N68086
            for {
                if (!jfirst_N68086) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N68086 = false
                if (!jt(jb(l_i < l_size))) {
                    break
                }
            l_word = jm_get_1__hI(l_list, l_i)
            if (jexc != 0) {
    break
    }
            var jif_N68169 int64 = 0
    if jt(jm_isEmpty_1__hS(l_stringValidationUtil, l_word)) {
    jif_N68169 = l_word
    } else {
    jif_N68169 = jm_toString_0(jm_append_1__hS(jm_appendchar_1__hS(StringMaker__new_0(), Character__s_toUpperCase_1__hC(jm_charAt_1__hI(l_word, 0))), jm_toLowerCase_0(jm_substring_1__hI(l_word, 1))))
    }
    l_word = jif_N68169
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuilder, l_word)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuilder)
    return 0
    return 0
}

