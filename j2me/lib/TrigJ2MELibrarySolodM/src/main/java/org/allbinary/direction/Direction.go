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
// jpackage org.allbinary.direction

// jclass Direction extends Object
// jfield Direction name otherName value frameFactor
var Direction__sinit int64 = 0
var Direction__sv_directionArray int64 = 0
func Direction__sget_directionArray() int64 {
    Direction__clinit()
    return Direction__sv_directionArray
    return 0
}
func Direction__sset_directionArray(v int64) int64 {
    Direction__clinit()
    Direction__sv_directionArray = v
    return v
    return 0
}
func Direction__clinit() int64 {
    if (Direction__sinit != 0) {
        return 0
    }
    Direction__sinit = 1
    Object__clinit()
    Direction__sv_directionArray = jr_newArray(13)
    return 0
    return 0
}
func Direction__initFields(this int64) int64 {
    return 0
    return 0
}
func Direction__init_4(this int64, p_name int64, p_otherName int64, p_value int64, p_frameFactor int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_otherName int64 = p_otherName
    _ = l_otherName
    var l_value int64 = p_value
    _ = l_value
    var l_frameFactor int64 = p_frameFactor
    _ = l_frameFactor
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Direction__initFields(this)
        Direction__uset_name(this, l_name)
        Direction__uset_otherName(this, l_otherName)
        Direction__uset_value(this, l_value)
        Direction__uset_frameFactor(this, l_frameFactor)
        jr_aset(Direction__sget_directionArray(), l_value, this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Direction__new_4(p_name int64, p_otherName int64, p_value int64, p_frameFactor int64) int64 {
    Direction__clinit()
    var this int64 = jnew(jcid_Direction, jsize_Direction)
    _ = this
    Direction__init_4(this, p_name, p_otherName, p_value, p_frameFactor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Direction__s_getInstance_1__pI(p_direction int64) int64 {
    Direction__clinit()
    var l_direction int64 = p_direction
    _ = l_direction
        return jr_aget(Direction__sget_directionArray(), l_direction)
    return 0
    return 0
}
func Direction__m_getValue_0(this int64) int64 {
        return Direction__uget_value(this)
    return 0
    return 0
}
func Direction__m_getFrameFactor_0(this int64) int64 {
        return Direction__uget_frameFactor(this)
    return 0
    return 0
}
func Direction__m_getOtherName_0(this int64) int64 {
        return Direction__uget_otherName(this)
    return 0
    return 0
}
func Direction__m_getName_0(this int64) int64 {
        return Direction__uget_name(this)
    return 0
    return 0
}
func Direction__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_564ed23d0229, "Direction: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f5a0f113a53c, " Or: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1(l_stringBuffer, jr_strOf(jm_getOtherName_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7f095bf18c67, " Value: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, Direction__uget_value(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_564ed23d0229 int64 = 0
var jls_f5a0f113a53c int64 = 0
var jls_7f095bf18c67 int64 = 0

