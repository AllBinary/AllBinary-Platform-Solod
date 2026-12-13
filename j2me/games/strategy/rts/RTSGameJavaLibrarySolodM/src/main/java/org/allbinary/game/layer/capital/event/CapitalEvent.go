// 
// AllBinary Open License Version 1 
// Copyright (c) 2002 AllBinary 
//  
// By agreeing to this license you and any business entity you represent are 
// legally bound to the AllBinary Open License Version 1 legal agreement. 
//  
// You may obtain the AllBinary Open License Version 1 legal agreement from 
// AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
//  
// Created By: Travis Berthelot  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.layer.capital.event

// jclass CapitalEvent extends AllBinaryEventObject
// jfield CapitalEvent value
var CapitalEvent__sinit int64 = 0
func CapitalEvent__clinit() int64 {
    if (CapitalEvent__sinit != 0) {
        return 0
    }
    CapitalEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func CapitalEvent__initFields(this int64) int64 {
    return 0
    return 0
}
func CapitalEvent__init_1(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        CapitalEvent__initFields(this)
    return 0
    return 0
}
func CapitalEvent__new_1(p_anyType int64) int64 {
    CapitalEvent__clinit()
    var this int64 = jnew(jcid_CapitalEvent, jsize_CapitalEvent)
    _ = this
    CapitalEvent__init_1(this, p_anyType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CapitalEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d3e81a20996b, "CapitalEvent: Value: \x0a"))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getValue_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func CapitalEvent__m_getValue_0(this int64) int64 {
        return CapitalEvent__uget_value(this)
    return 0
    return 0
}
func CapitalEvent__m_setValue_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        CapitalEvent__uset_value(this, l_value)
    return 0
    return 0
}
var jls_d3e81a20996b int64 = 0

