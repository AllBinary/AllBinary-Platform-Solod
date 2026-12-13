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
// jpackage org.allbinary.logic.java.bool

// jclass BooleanUtil extends Object
// jfield BooleanUtil tsUtil
var BooleanUtil__sinit int64 = 0
var BooleanUtil__sv_instance int64 = 0
func BooleanUtil__sget_instance() int64 {
    BooleanUtil__clinit()
    return BooleanUtil__sv_instance
    return 0
}
func BooleanUtil__sset_instance(v int64) int64 {
    BooleanUtil__clinit()
    BooleanUtil__sv_instance = v
    return v
    return 0
}
func BooleanUtil__clinit() int64 {
    if (BooleanUtil__sinit != 0) {
        return 0
    }
    BooleanUtil__sinit = 1
    Object__clinit()
    BooleanUtil__sv_instance = BooleanUtil__new_0()
    return 0
    return 0
}
func BooleanUtil__initFields(this int64) int64 {
    BooleanUtil__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BooleanUtil__s_getInstance_0() int64 {
    BooleanUtil__clinit()
        return BooleanUtil__sget_instance()
    return 0
    return 0
}
func BooleanUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BooleanUtil__initFields(this)
    return 0
    return 0
}
func BooleanUtil__new_0() int64 {
    BooleanUtil__clinit()
    var this int64 = jnew(jcid_BooleanUtil, jsize_BooleanUtil)
    _ = this
    BooleanUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BooleanUtil__m_getFromString_1__pS(this int64, p_booleanString int64) int64 {
    var l_booleanString int64 = p_booleanString
    _ = l_booleanString
        var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
        _ = l_stringValidationUtil
        if (jexc != 0) {
    return 0
    }
        var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
        _ = l_booleanFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isEmpty_1__hS(l_stringValidationUtil, l_booleanString)) {
            return 0
        }
        var l_booleanStringLowerCase int64 = jm_toLowerCase_0(l_booleanString)
        _ = l_booleanStringLowerCase
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_compareTo_2__hSS(BooleanUtil__uget_tsUtil(this), l_booleanStringLowerCase, jgetf_TRUE_STRING(l_booleanFactory)) == 0)) {
            return 1
        } else if jt(jb(jm_compareTo_2__hSS(BooleanUtil__uget_tsUtil(this), l_booleanStringLowerCase, jgetf_FALSE_STRING(l_booleanFactory)) == 0)) {
            return 0
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_81a18738528d, "Invalid booleanString - Must be true or false")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BooleanUtil__m_isStringBoolean_1__pS(this int64, p_booleanString int64) int64 {
    var l_booleanString int64 = p_booleanString
    _ = l_booleanString
        var l_booleanFactory int64 = BooleanFactory__s_getInstance_0()
        _ = l_booleanFactory
        if (jexc != 0) {
    return 0
    }
        var l_booleanStringLowerCase int64 = jm_toLowerCase_0(l_booleanString)
        _ = l_booleanStringLowerCase
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jm_compareTo_1__hS(l_booleanStringLowerCase, jgetf_TRUE_STRING(l_booleanFactory)) == 0)) || jt(jb(jm_compareTo_1__hS(l_booleanStringLowerCase, jgetf_FALSE_STRING(l_booleanFactory)) == 0)))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func BooleanUtil__m_toStringFromBooleanArray_1__pA(this int64, p_booleanArray int64) int64 {
    var l_booleanArray int64 = p_booleanArray
    _ = l_booleanArray
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_booleanArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67537 bool = true
_ = jfirst_N67537
            for {
                if (!jfirst_N67537) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67537 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_appendboolean_1__hZ(l_stringMaker, jr_aget(l_booleanArray, l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringMaker)
    return 0
    return 0
}
var jls_81a18738528d int64 = 0

