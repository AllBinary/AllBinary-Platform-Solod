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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonLocationHelper extends Object
// jfield TouchButtonLocationHelper totalColumns totalRows columnsRemainder rowsRemainder columnsRemainderHalf rowsRemainderHalf
var TouchButtonLocationHelper__sinit int64 = 0
func TouchButtonLocationHelper__clinit() int64 {
    if (TouchButtonLocationHelper__sinit != 0) {
        return 0
    }
    TouchButtonLocationHelper__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TouchButtonLocationHelper__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonLocationHelper__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonLocationHelper__initFields(this)
        var l_buttonSize int64 = jgetf_STANDARD_BUTTON_SIZE(CommonButtons__s_getInstance_0())
        _ = l_buttonSize
        if (jexc != 0) {
    return 0
    }
        var l_displayInfo int64 = DisplayInfoSingleton__s_getInstance_0()
        _ = l_displayInfo
        if (jexc != 0) {
    return 0
    }
        TouchButtonLocationHelper__uset_totalColumns(this, Math__s_roundFloat_1(jd2f(jd(jf(jd2f(jl2d(jm_getLastWidth_0(l_displayInfo)))) / jf(jd2f(jl2d(l_buttonSize)))))))
        if (jexc != 0) {
    return 0
    }
        TouchButtonLocationHelper__uset_totalRows(this, Math__s_roundFloat_1(jd2f(jd(jf(jd2f(jl2d(jm_getLastHeight_0(l_displayInfo)))) / jf(jd2f(jl2d(l_buttonSize)))))))
        if (jexc != 0) {
    return 0
    }
        TouchButtonLocationHelper__uset_columnsRemainder(this, jirem(jm_getLastWidth_0(l_displayInfo), l_buttonSize))
        if (jexc != 0) {
    return 0
    }
        TouchButtonLocationHelper__uset_columnsRemainderHalf(this, (jishr(TouchButtonLocationHelper__uget_columnsRemainder(this), 1)))
        TouchButtonLocationHelper__uset_rowsRemainder(this, jirem(jm_getLastHeight_0(l_displayInfo), l_buttonSize))
        if (jexc != 0) {
    return 0
    }
        TouchButtonLocationHelper__uset_rowsRemainderHalf(this, (jishr(TouchButtonLocationHelper__uget_rowsRemainder(this), 1)))
    return 0
    return 0
}
func TouchButtonLocationHelper__new_0() int64 {
    TouchButtonLocationHelper__clinit()
    var this int64 = jnew(jcid_TouchButtonLocationHelper, jsize_TouchButtonLocationHelper)
    _ = this
    TouchButtonLocationHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonLocationHelper__m_getTotalColumns_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_totalColumns(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_getTotalRows_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_totalRows(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_getColumnsRemainder_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_columnsRemainder(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_getRowsRemainder_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_rowsRemainder(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_getColumnsRemainderHalf_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_columnsRemainderHalf(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_getRowsRemainderHalf_0(this int64) int64 {
        return TouchButtonLocationHelper__uget_rowsRemainderHalf(this)
    return 0
    return 0
}
func TouchButtonLocationHelper__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_977ce49f1caa, "totalColumns: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_totalColumns(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bce4e3c1ea64, " totalRows: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_totalRows(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b43fbf684602, " columnsRemainder: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_columnsRemainder(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2c18f018d768, " rowsRemainder: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_rowsRemainder(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_97cc3a2dbae9, " columnsRemainderHalf: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_columnsRemainderHalf(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9f5916955afe, " rowsRemainderHalf: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, TouchButtonLocationHelper__uget_rowsRemainderHalf(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_977ce49f1caa int64 = 0
var jls_bce4e3c1ea64 int64 = 0
var jls_b43fbf684602 int64 = 0
var jls_2c18f018d768 int64 = 0
var jls_97cc3a2dbae9 int64 = 0
var jls_9f5916955afe int64 = 0

