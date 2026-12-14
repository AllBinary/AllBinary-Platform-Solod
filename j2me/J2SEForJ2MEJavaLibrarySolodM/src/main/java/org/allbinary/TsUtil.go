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
func TsUtil__m_getRecord_2__pOI(this int64, p_anyType int64, p_recordId int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_recordId int64 = p_recordId
    _ = l_recordId
        var l_recordStore int64 = l_anyType
        _ = l_recordStore
        var l_data int64 = 0
        _ = l_data
        {
            l_data = jr_newArray(jm_getRecordSize_1__hI(l_recordStore, l_recordId))
            if (jexc != 0) {
    return 0
    }
            jm_getRecord_3__hIAI__xint_byteA_int(l_recordStore, l_recordId, l_data, 0)
            if (jexc != 0) {
    return 0
    }
        }
        var jif_N71984 int64 = 0
    if jt(jb(jr_alen(l_data) < 1)) {
    jif_N71984 = jgetf_NULL_BYTE_ARRAY(NullUtil__s_getInstance_0())
    } else {
    jif_N71984 = l_data
    }
    return jif_N71984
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
func TsUtil__m_equalIgnoreCase_2__pSS(this int64, p_a int64, p_b int64) int64 {
    var l_a int64 = p_a
    _ = l_a
    var l_b int64 = p_b
    _ = l_b
        return jm_equalsIgnoreCase_1__hS(l_a, l_b)
    return 0
    return 0
}
func TsUtil__m_equalsNotstring_2__pOO(this int64, p_anyType int64, p_object2 int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_object2 int64 = p_object2
    _ = l_object2
        return jm_equals_1__hO__xAny(l_anyType, l_object2)
    return 0
    return 0
}
func TsUtil__m_getClassClassLoader_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        return jm_getClassLoader_0(jr_classObject(jclass(l_anyType)))
    return 0
    return 0
}
func TsUtil__m_toNumberFromChar_1__pC(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return l_value
    return 0
    return 0
}
func TsUtil__m_toNumber_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        return l_value
    return 0
    return 0
}
func TsUtil__m_getByteArray_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        return jm_getBytes_0(l_string)
    return 0
    return 0
}
func TsUtil__m_isItemListener_1__pO(this int64, p_owner int64) int64 {
    var l_owner int64 = p_owner
    _ = l_owner
        if jt(jb(jisa(jclass(l_owner), jcid_Form))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func TsUtil__m_gc_0(this int64) int64 {
        System__s_gc_0()
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

