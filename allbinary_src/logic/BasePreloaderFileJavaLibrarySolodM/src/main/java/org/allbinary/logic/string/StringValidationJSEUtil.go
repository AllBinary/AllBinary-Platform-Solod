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

// jclass StringValidationJSEUtil extends Object
var StringValidationJSEUtil__sinit int64 = 0
func StringValidationJSEUtil__clinit() int64 {
    if (StringValidationJSEUtil__sinit != 0) {
        return 0
    }
    StringValidationJSEUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func StringValidationJSEUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func StringValidationJSEUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    StringValidationJSEUtil__initFields(this)
    return 0
    return 0
}
func StringValidationJSEUtil__new_0() int64 {
    StringValidationJSEUtil__clinit()
    var this int64 = jnew(jcid_StringValidationJSEUtil, jsize_StringValidationJSEUtil)
    _ = this
    StringValidationJSEUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StringValidationJSEUtil__s_isBlank_1__pS(p_string int64) int64 {
    StringValidationJSEUtil__clinit()
    var l_string int64 = p_string
    _ = l_string
        var l_len int64 = jm_length_0(l_string)
        _ = l_len
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N66168 bool = true
_ = jfirst_N66168
            for {
                if (!jfirst_N66168) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N66168 = false
                if (!jt(jb(l_i < l_len))) {
                    break
                }
            var l_c int64 = jm_charAt_1__hI(l_string, l_i)
            _ = l_c
            if (jexc != 0) {
    break
    }
            if jt(jb(Character__s_isWhitespace_1__hC(l_c) == 0)) {
                return 0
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

