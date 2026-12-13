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
// jpackage org.allbinary.logic.math

// jclass PrimitiveLongSingleton extends Object
// jfield PrimitiveLongSingleton UNK NUMBER_ARRAY NUMBER_CHAR_ARRAY NUMBER_CHAR_ARRAYS ZERO
var PrimitiveLongSingleton__sinit int64 = 0
var PrimitiveLongSingleton__sv_instance int64 = 0
func PrimitiveLongSingleton__sget_instance() int64 {
    PrimitiveLongSingleton__clinit()
    return PrimitiveLongSingleton__sv_instance
    return 0
}
func PrimitiveLongSingleton__sset_instance(v int64) int64 {
    PrimitiveLongSingleton__clinit()
    PrimitiveLongSingleton__sv_instance = v
    return v
    return 0
}
func PrimitiveLongSingleton__clinit() int64 {
    if (PrimitiveLongSingleton__sinit != 0) {
        return 0
    }
    PrimitiveLongSingleton__sinit = 1
    Object__clinit()
    PrimitiveLongSingleton__sv_instance = PrimitiveLongSingleton__new_0()
    return 0
    return 0
}
func PrimitiveLongSingleton__initFields(this int64) int64 {
    PrimitiveLongSingleton__uset_UNK(this, jr_aput(jr_aput(jr_aput(jr_newArray(3), 0, 85), 1, 110), 2, 107))
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongSingleton__uset_NUMBER_ARRAY(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(10), 0, 0), 1, 1), 2, 2), 3, 3), 4, 4), 5, 5), 6, 6), 7, 7), 8, 8), 9, 9))
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongSingleton__uset_NUMBER_CHAR_ARRAY(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(10), 0, 48), 1, 49), 2, 50), 3, 51), 4, 52), 5, 53), 6, 54), 7, 55), 8, 56), 9, 57))
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongSingleton__uset_NUMBER_CHAR_ARRAYS(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(10), 0, jr_aput(jr_newArray(1), 0, 48)), 1, jr_aput(jr_newArray(1), 0, 49)), 2, jr_aput(jr_newArray(1), 0, 50)), 3, jr_aput(jr_newArray(1), 0, 51)), 4, jr_aput(jr_newArray(1), 0, 52)), 5, jr_aput(jr_newArray(1), 0, 53)), 6, jr_aput(jr_newArray(1), 0, 54)), 7, jr_aput(jr_newArray(1), 0, 55)), 8, jr_aput(jr_newArray(1), 0, 56)), 9, jr_aput(jr_newArray(1), 0, 57)))
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongSingleton__uset_ZERO(this, jr_aput(jr_newArray(1), 0, jr_aget(PrimitiveLongSingleton__uget_NUMBER_CHAR_ARRAY(this), 0)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PrimitiveLongSingleton__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PrimitiveLongSingleton__initFields(this)
    return 0
}
func PrimitiveLongSingleton__new_0() int64 {
    PrimitiveLongSingleton__clinit()
    var this int64 = jnew(jcid_PrimitiveLongSingleton, jsize_PrimitiveLongSingleton)
    _ = this
    PrimitiveLongSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PrimitiveLongSingleton__s_getInstance_0() int64 {
    PrimitiveLongSingleton__clinit()
        return PrimitiveLongSingleton__sget_instance()
    return 0
    return 0
}
func PrimitiveLongSingleton__m_getNumberFromChar_1__pC(this int64, p_numberAsChar int64) int64 {
    var l_numberAsChar int64 = p_numberAsChar
    _ = l_numberAsChar
        var l_size int64 = jr_alen(PrimitiveLongSingleton__uget_NUMBER_CHAR_ARRAY(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66717 bool = true
_ = jfirst_N66717
            for {
                if (!jfirst_N66717) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66717 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(PrimitiveLongSingleton__uget_NUMBER_CHAR_ARRAY(this), l_index) == l_numberAsChar)) {
                return jr_aget(PrimitiveLongSingleton__uget_NUMBER_ARRAY(this), l_index)
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jthrow(Exception__new_1(jm_toString_0(jm_appendchar_1__hC(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_76df3c689e0b, "numberAsChar was not in array: ")), l_numberAsChar))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_76df3c689e0b int64 = 0

