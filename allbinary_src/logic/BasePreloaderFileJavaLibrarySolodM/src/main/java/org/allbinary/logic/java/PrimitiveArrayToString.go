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
// jpackage org.allbinary.logic.java

// jclass PrimitiveArrayToString extends Object
var PrimitiveArrayToString__sinit int64 = 0
func PrimitiveArrayToString__clinit() int64 {
    if (PrimitiveArrayToString__sinit != 0) {
        return 0
    }
    PrimitiveArrayToString__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PrimitiveArrayToString__initFields(this int64) int64 {
    return 0
    return 0
}
func PrimitiveArrayToString__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PrimitiveArrayToString__initFields(this)
    return 0
}
func PrimitiveArrayToString__new_0() int64 {
    PrimitiveArrayToString__clinit()
    var this int64 = jnew(jcid_PrimitiveArrayToString, jsize_PrimitiveArrayToString)
    _ = this
    PrimitiveArrayToString__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PrimitiveArrayToString__s_toString_1__pA(p_floats int64) int64 {
    PrimitiveArrayToString__clinit()
    var l_floats int64 = p_floats
    _ = l_floats
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66068 bool = true
_ = jfirst_N66068
            for {
                if (!jfirst_N66068) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66068 = false
                if (!jt(jb(l_index < jr_alen(l_floats)))) {
                    break
                }
            jm_appendfloat_1__hD(l_stringBuffer, jr_aget(l_floats, l_index))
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

