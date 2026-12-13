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
// jpackage org.allbinary.game.layer.hud

// jclass LapInfo extends Object
// jfield LapInfo numberOfLaps totalLaps
var LapInfo__sinit int64 = 0
var LapInfo__sv_NULL_LAP_INFO int64 = 0
func LapInfo__sget_NULL_LAP_INFO() int64 {
    LapInfo__clinit()
    return LapInfo__sv_NULL_LAP_INFO
    return 0
}
func LapInfo__sset_NULL_LAP_INFO(v int64) int64 {
    LapInfo__clinit()
    LapInfo__sv_NULL_LAP_INFO = v
    return v
    return 0
}
func LapInfo__clinit() int64 {
    if (LapInfo__sinit != 0) {
        return 0
    }
    LapInfo__sinit = 1
    Object__clinit()
    LapInfo__sv_NULL_LAP_INFO = LapInfo__new_1((-1))
    return 0
    return 0
}
func LapInfo__initFields(this int64) int64 {
    return 0
    return 0
}
func LapInfo__init_1(this int64, p_totalLaps int64) int64 {
    var l_totalLaps int64 = p_totalLaps
    _ = l_totalLaps
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LapInfo__initFields(this)
        LapInfo__uset_totalLaps(this, l_totalLaps)
        LapInfo__uset_numberOfLaps(this, 1)
    return 0
    return 0
}
func LapInfo__new_1(p_totalLaps int64) int64 {
    LapInfo__clinit()
    var this int64 = jnew(jcid_LapInfo, jsize_LapInfo)
    _ = this
    LapInfo__init_1(this, p_totalLaps)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LapInfo__m_add_0(this int64) int64 {
        LapInfo__uset_numberOfLaps(this, ji(LapInfo__uget_numberOfLaps(this) + 1))
    return 0
    return 0
}
func LapInfo__m_getCurrentLap_0(this int64) int64 {
        return LapInfo__uget_numberOfLaps(this)
    return 0
    return 0
}
func LapInfo__m_getTotalLaps_0(this int64) int64 {
        return LapInfo__uget_totalLaps(this)
    return 0
    return 0
}
func LapInfo__m_isDone_0(this int64) int64 {
        if jt(jb(LapInfo__uget_numberOfLaps(this) >= LapInfo__uget_totalLaps(this))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func LapInfo__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a23531d1f6a1, "isDone: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isDone_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8795500b661b, " CurrentLap: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getCurrentLap_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2c789e3990a8, " Total Laps: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getTotalLaps_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_a23531d1f6a1 int64 = 0
var jls_8795500b661b int64 = 0
var jls_2c789e3990a8 int64 = 0

