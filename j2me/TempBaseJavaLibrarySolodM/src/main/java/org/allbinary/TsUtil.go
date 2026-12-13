// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary

// jclass TsUtil extends Object
var TsUtil__sinit int64 = 0
var TsUtil__sv_instance int64 = 0
func TsUtil__sget_instance() int64 {
    TsUtil__clinit()
    return TsUtil__sv_instance
    return 0
}
func TsUtil__sset_instance(v int64) int64 {
    TsUtil__clinit()
    TsUtil__sv_instance = v
    return v
    return 0
}
func TsUtil__clinit() int64 {
    if (TsUtil__sinit != 0) {
        return 0
    }
    TsUtil__sinit = 1
    Object__clinit()
    TsUtil__sv_instance = TsUtil__new_0()
    return 0
    return 0
}
func TsUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func TsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TsUtil__initFields(this)
    return 0
}
func TsUtil__new_0() int64 {
    TsUtil__clinit()
    var this int64 = jnew(jcid_TsUtil, jsize_TsUtil)
    _ = this
    TsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TsUtil__s_getInstance_0() int64 {
    TsUtil__clinit()
        return TsUtil__sget_instance()
    return 0
    return 0
}
func TsUtil__m_longBitsToDouble_1__pL(this int64, p_bits int64) int64 {
    var l_bits int64 = p_bits
    _ = l_bits
        return Double__s_longBitsToDouble_1__hL(l_bits)
    return 0
    return 0
}
func TsUtil__m_intBitsToFloat_1__pI(this int64, p_bits int64) int64 {
    var l_bits int64 = p_bits
    _ = l_bits
        return Float__s_intBitsToFloat_1__hI(l_bits)
    return 0
    return 0
}
func TsUtil__m_hashCode_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        return jm_hashCode_0(l_anyType)
    return 0
    return 0
}
func TsUtil__m_waitFor_2__pOL(this int64, p_any int64, p_timeoutMillis int64) int64 {
    var l_any int64 = p_any
    _ = l_any
    var l_timeoutMillis int64 = p_timeoutMillis
    _ = l_timeoutMillis
        var l_anyType int64 = l_any
        _ = l_anyType
        jm_wait_1__hL(l_anyType, l_timeoutMillis)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TsUtil__m_compareTo_2__pSS(this int64, p_a int64, p_b int64) int64 {
    var l_a int64 = p_a
    _ = l_a
    var l_b int64 = p_b
    _ = l_b
        return jm_compareTo_1__hS(l_a, l_b)
    return 0
    return 0
}

