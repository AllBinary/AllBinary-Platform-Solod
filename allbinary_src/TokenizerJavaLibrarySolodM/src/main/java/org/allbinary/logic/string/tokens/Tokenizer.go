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
// jpackage org.allbinary.logic.string.tokens

// jclass Tokenizer extends Object
// jfield Tokenizer sep endSep
var Tokenizer__sinit int64 = 0
func Tokenizer__clinit() int64 {
    if (Tokenizer__sinit != 0) {
        return 0
    }
    Tokenizer__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Tokenizer__initFields(this int64) int64 {
    Tokenizer__uset_endSep(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Tokenizer__init_1(this int64, p_sep int64) int64 {
    var l_sep int64 = p_sep
    _ = l_sep
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Tokenizer__initFields(this)
        if jt(jb(jm_compareTo_2__hSS(TsUtil__s_getInstance_0(), l_sep, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_2bd8e00bd189, "Sep provided is not valid")))
            if (jexc != 0) {
    return 0
    }
        }
        Tokenizer__uset_sep(this, l_sep)
    return 0
    return 0
}
func Tokenizer__new_1(p_sep int64) int64 {
    Tokenizer__clinit()
    var this int64 = jnew(jcid_Tokenizer, jsize_Tokenizer)
    _ = this
    Tokenizer__init_1(this, p_sep)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Tokenizer__m_setSep_1__pS(this int64, p_sep int64) int64 {
    var l_sep int64 = p_sep
    _ = l_sep
        Tokenizer__uset_sep(this, l_sep)
    return 0
    return 0
}
func Tokenizer__m_setEndSep_1__pS(this int64, p_endSep int64) int64 {
    var l_endSep int64 = p_endSep
    _ = l_endSep
        Tokenizer__uset_endSep(this, l_endSep)
    return 0
    return 0
}
func Tokenizer__m_getInsideSep_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        var l_tokenList int64 = BasicArrayListD__new_0()
        _ = l_tokenList
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = 0
        _ = l_index
        var l_size int64 = jm_length_0(l_string)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        for jt(jb(l_index < l_size)) {
            l_index = jm_indexOf_2__hSI(l_string, Tokenizer__uget_sep(this), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_index != (-1))) {
                var l_end int64 = jm_indexOf_2__hSI(l_string, Tokenizer__uget_endSep(this), ji(l_index + jm_length_0(Tokenizer__uget_sep(this))))
                _ = l_end
                if (jexc != 0) {
    break
    }
                if jt(jb(l_end != (-1))) {
                    jm_add_1__hS(l_tokenList, jm_substring_2__hII(l_string, ji(l_index + jm_length_0(Tokenizer__uget_sep(this))), ji(l_end - (ji(jm_length_0(Tokenizer__uget_endSep(this)) - 1)))))
                    if (jexc != 0) {
    break
    }
                    l_index = ji(l_end + jm_length_0(Tokenizer__uget_endSep(this)))
                    if (jexc != 0) {
    break
    }
                } else {
                }
            } else {
                break
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_tokenList
    return 0
    return 0
}
func Tokenizer__m_getTokensFromString_2__pSO(this int64, p_string int64, p_tokenVector int64) int64 {
    var l_string int64 = p_string
    _ = l_string
    var l_tokenVector int64 = p_tokenVector
    _ = l_tokenVector
        var l_index int64 = 0
        _ = l_index
        var l_end int64 = 0
        _ = l_end
        for jt(jb(l_index < jm_length_0(l_string))) {
            l_end = jm_indexOf_2__hSI(l_string, Tokenizer__uget_sep(this), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_end != (-1))) {
                jm_add_1__hS(l_tokenVector, jm_substring_2__hII(l_string, l_index, l_end))
                if (jexc != 0) {
    break
    }
                l_index = ji(l_end + jm_length_0(Tokenizer__uget_sep(this)))
                if (jexc != 0) {
    break
    }
            } else {
                jm_add_1__hS(l_tokenVector, jm_substring_2__hII(l_string, l_index, jm_length_0(l_string)))
                if (jexc != 0) {
    break
    }
                break
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_tokenVector
    return 0
    return 0
}
func Tokenizer__m_getTokens_1__pO(this int64, p_stringVector int64) int64 {
    var l_stringVector int64 = p_stringVector
    _ = l_stringVector
        var l_tokenHashtable int64 = jm_createHashtable_0(StdUtil__s_getInstance_0())
        _ = l_tokenHashtable
        if (jexc != 0) {
    return 0
    }
        var l_string int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        _ = l_string
        if (jexc != 0) {
    return 0
    }
        var l_end int64 = 0
        _ = l_end
        var l_size int64 = jm_size_0(l_stringVector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70873 bool = true
_ = jfirst_N70873
            for {
                if (!jfirst_N70873) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70873 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_string = jr_aget(jgetf_objectArray(l_stringVector), l_index)
            if (jexc != 0) {
    break
    }
            l_end = jm_indexOf_1__hS(l_string, Tokenizer__uget_sep(this))
            if (jexc != 0) {
    break
    }
            if jt(jb(l_end >= 0)) {
                jm_put_2__hSS(l_tokenHashtable, jm_substring_2__hII(l_string, 0, l_end), jm_substring_2__hII(l_string, ji(l_end + 1), jm_length_0(l_string)))
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_tokenHashtable
    return 0
    return 0
}
var jls_2bd8e00bd189 int64 = 0

