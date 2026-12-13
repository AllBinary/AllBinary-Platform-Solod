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

// jclass PrimitiveLongUtil extends Object
// jfield PrimitiveLongUtil logUtil powerOfTen maxValue maxDigits charArray currentTotalDigits primitiveLongSingleton
var PrimitiveLongUtil__sinit int64 = 0
func PrimitiveLongUtil__clinit() int64 {
    if (PrimitiveLongUtil__sinit != 0) {
        return 0
    }
    PrimitiveLongUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PrimitiveLongUtil__initFields(this int64) int64 {
    PrimitiveLongUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongUtil__uset_primitiveLongSingleton(this, PrimitiveLongSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PrimitiveLongUtil__s_createPowerOfTen_1__pI(p_powerOfTen int64) int64 {
    PrimitiveLongUtil__clinit()
    var l_powerOfTen int64 = p_powerOfTen
    _ = l_powerOfTen
        var l_primitiveLongUtil int64 = PrimitiveLongUtil__new_2(l_powerOfTen, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
        _ = l_primitiveLongUtil
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jirem(l_powerOfTen, 10) != 0)) {
            var l_logUtil int64 = LogUtil__s_getInstance_0()
            _ = l_logUtil
            if (jexc != 0) {
    return 0
    }
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSO__xString_PrimitiveLongUtil_String_Exception(l_logUtil, jgetf_EXCEPTION(l_commonStrings), l_primitiveLongUtil, jgetf_CONSTRUCTOR(l_commonStrings), Exception__new_1(jr_literal(&jls_fa0fa318a5ba, "Max must be power of 10")))
            if (jexc != 0) {
    return 0
    }
        }
        return l_primitiveLongUtil
    return 0
    return 0
}
func PrimitiveLongUtil__init_2(this int64, p_powerOfTen int64, p_unused int64) int64 {
    var l_powerOfTen int64 = p_powerOfTen
    _ = l_powerOfTen
    var l_unused int64 = p_unused
    _ = l_unused
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PrimitiveLongUtil__initFields(this)
        PrimitiveLongUtil__uset_maxDigits(this, jm_getTotalDigits_1__hI(MathUtil__s_getInstance_0(), l_powerOfTen))
        if (jexc != 0) {
    return 0
    }
        PrimitiveLongUtil__uset_powerOfTen(this, l_powerOfTen)
        PrimitiveLongUtil__uset_maxValue(this, ji((ji(l_powerOfTen * 10)) - 1))
        PrimitiveLongUtil__uset_charArray(this, jr_newArray(PrimitiveLongUtil__uget_maxDigits(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PrimitiveLongUtil__new_2(p_powerOfTen int64, p_unused int64) int64 {
    PrimitiveLongUtil__clinit()
    var this int64 = jnew(jcid_PrimitiveLongUtil, jsize_PrimitiveLongUtil)
    _ = this
    PrimitiveLongUtil__init_2(this, p_powerOfTen, p_unused)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PrimitiveLongUtil__m_getCharArray_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        if jt(jb(l_value < 10)) {
            jm_setCurrentTotalDigits_1__hI(this, 1)
            if (jexc != 0) {
    return 0
    }
            return jr_aget(jgetf_NUMBER_CHAR_ARRAYS(PrimitiveLongUtil__uget_primitiveLongSingleton(this)), l_value)
        }
        if jt(jb(l_value > PrimitiveLongUtil__uget_maxValue(this))) {
            jm_setCurrentTotalDigits_1__hI(this, 3)
            if (jexc != 0) {
    return 0
    }
            return jgetf_UNK(PrimitiveLongUtil__uget_primitiveLongSingleton(this))
        }
        var l_index int64 = 0
        _ = l_index
        var l_div int64 = PrimitiveLongUtil__uget_powerOfTen(this)
        _ = l_div
        var l_lastValue int64 = 0
        _ = l_lastValue
        for jt(jb(l_div >= 1)) {
            var l_digit int64 = jidiv((ji(l_value - l_lastValue)), l_div)
            _ = l_digit
            if jt(jb(jt(jb(l_digit >= 0)) && jt(jb(l_digit < 10)))) {
                if jt(jb(jt(jb(l_digit == 0)) && jt(jb(l_index == 0)))) {
                } else {
                    jr_aset(PrimitiveLongUtil__uget_charArray(this), jr_postinc(&l_index), jr_aget(jgetf_NUMBER_CHAR_ARRAY(PrimitiveLongUtil__uget_primitiveLongSingleton(this)), l_digit))
                    if (jexc != 0) {
    break
    }
                }
                l_lastValue = ji(l_lastValue + ji(l_digit * l_div))
            }
            l_div = jidiv(l_div, 10)
        }
        if (jexc != 0) {
    return 0
    }
        jm_setCurrentTotalDigits_1__hI(this, l_index)
        if (jexc != 0) {
    return 0
    }
        return PrimitiveLongUtil__uget_charArray(this)
    return 0
    return 0
}
func PrimitiveLongUtil__m_setCurrentTotalDigits_1__pI(this int64, p_currentTotalDigits int64) int64 {
    var l_currentTotalDigits int64 = p_currentTotalDigits
    _ = l_currentTotalDigits
        PrimitiveLongUtil__uset_currentTotalDigits(this, l_currentTotalDigits)
    return 0
    return 0
}
func PrimitiveLongUtil__m_getCurrentTotalDigits_0(this int64) int64 {
        return PrimitiveLongUtil__uget_currentTotalDigits(this)
    return 0
    return 0
}
func PrimitiveLongUtil__m_getMaxDigits_0(this int64) int64 {
        return PrimitiveLongUtil__uget_maxDigits(this)
    return 0
    return 0
}
var jls_fa0fa318a5ba int64 = 0

