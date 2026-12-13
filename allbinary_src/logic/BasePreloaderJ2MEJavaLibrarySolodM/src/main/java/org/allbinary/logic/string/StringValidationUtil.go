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

// jclass StringValidationUtil extends Object
// jfield StringValidationUtil stringUtil tsUtil
var StringValidationUtil__sinit int64 = 0
var StringValidationUtil__sv_instance int64 = 0
func StringValidationUtil__sget_instance() int64 {
    StringValidationUtil__clinit()
    return StringValidationUtil__sv_instance
    return 0
}
func StringValidationUtil__sset_instance(v int64) int64 {
    StringValidationUtil__clinit()
    StringValidationUtil__sv_instance = v
    return v
    return 0
}
func StringValidationUtil__clinit() int64 {
    if (StringValidationUtil__sinit != 0) {
        return 0
    }
    StringValidationUtil__sinit = 1
    Object__clinit()
    StringValidationUtil__sv_instance = StringValidationUtil__new_0()
    return 0
    return 0
}
func StringValidationUtil__initFields(this int64) int64 {
    StringValidationUtil__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    StringValidationUtil__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func StringValidationUtil__s_getInstance_0() int64 {
    StringValidationUtil__clinit()
        return StringValidationUtil__sget_instance()
    return 0
    return 0
}
func StringValidationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StringValidationUtil__initFields(this)
    return 0
    return 0
}
func StringValidationUtil__new_0() int64 {
    StringValidationUtil__clinit()
    var this int64 = jnew(jcid_StringValidationUtil, jsize_StringValidationUtil)
    _ = this
    StringValidationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StringValidationUtil__m_containsSpaces_1__pS(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        if jt(jb(String__m_indexOfChar_1(l_value, 32) >= 0)) {
            return 1
        }
        return 0
    return 0
    return 0
}
func StringValidationUtil__m_isNumber_1__pS(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        var l_numberOfDecimalPoints int64 = 0
        _ = l_numberOfDecimalPoints
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66526 bool = true
_ = jfirst_N66526
            for {
                if (!jfirst_N66526) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66526 = false
                if (!jt(jb(l_index < jm_length_0(l_value)))) {
                    break
                }
            var l_digit int64 = jm_charAt_1__hI(l_value, l_index)
            _ = l_digit
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jnot(jm_isNumberFromChar_1__hC(this, l_digit))) && jt(jb(l_digit != 46)))) {
                return 0
            }
            if jt(jb(l_digit == 46)) {
                l_numberOfDecimalPoints = ji(l_numberOfDecimalPoints + 1)
                if jt(jb(l_numberOfDecimalPoints > 1)) {
                    return 0
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isNumberFromChar_1__pC(this int64, p_digit int64) int64 {
    var l_digit int64 = p_digit
    _ = l_digit
        if jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(jt(jb(l_digit != 48)) && jt(jb(l_digit != 49)))) && jt(jb(l_digit != 50)))) && jt(jb(l_digit != 51)))) && jt(jb(l_digit != 52)))) && jt(jb(l_digit != 53)))) && jt(jb(l_digit != 54)))) && jt(jb(l_digit != 55)))) && jt(jb(l_digit != 56)))) && jt(jb(l_digit != 57)))) {
            return 0
        }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isValidRequired_3__pSII(this int64, p_value int64, p_min int64, p_max int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
        if jt(jb(jt(jb(jm_length_0(l_value) < l_min)) || jt(jb(jm_length_0(l_value) > l_max)))) {
            return 0
        }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isValidRequiredNumber_3__pSII(this int64, p_value int64, p_min int64, p_max int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
        if jt(jb(jt(jb(jt(jm_isEmpty_1__hS(this, l_value)) || jt(jb(jm_length_0(l_value) < l_min)))) || jt(jb(jm_length_0(l_value) > l_max)))) {
            return 0
        }
        if jt(jnot(jm_isNumber_1__hS(this, l_value))) {
            return 0
        }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isValidNotRequired_3__pSII(this int64, p_value int64, p_min int64, p_max int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
        if jt(jb(jm_length_0(l_value) > 0)) {
            if jt(jb(jt(jb(jm_length_0(l_value) < l_min)) || jt(jb(jm_length_0(l_value) > l_max)))) {
                return 0
            }
        }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isValidNotRequiredNumber_3__pSII(this int64, p_value int64, p_min int64, p_max int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_min int64 = p_min
    _ = l_min
    var l_max int64 = p_max
    _ = l_max
        if jt(jb(jm_length_0(l_value) > 0)) {
            if jt(jb(jt(jb(jt(jb(jm_compareTo_2__hSS(StringValidationUtil__uget_tsUtil(this), l_value, jgetf_NULL_STRING(StringValidationUtil__uget_stringUtil(this))) == 0)) || jt(jb(jm_length_0(l_value) < l_min)))) || jt(jb(jm_length_0(l_value) > l_max)))) {
                return 0
            }
            if jt(jnot(jm_isNumber_1__hS(this, l_value))) {
                return 0
            }
        }
        return 1
    return 0
    return 0
}
func StringValidationUtil__m_isEmpty_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        if jt(jb(jt(jb(jm_compareTo_2__hSS(StringValidationUtil__uget_tsUtil(this), l_string, jgetf_NULL_STRING(StringValidationUtil__uget_stringUtil(this))) != 0)) && jt(jb(jm_compareTo_2__hSS(StringValidationUtil__uget_tsUtil(this), l_string, jgetf_EMPTY_STRING(StringValidationUtil__uget_stringUtil(this))) != 0)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}

