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
// jpackage org.allbinary.logic.io

// jclass NullOutputStream extends OutputStream
var NullOutputStream__sinit int64 = 0
var NullOutputStream__sv_NULL_OUTPUT_STREAM int64 = 0
func NullOutputStream__sget_NULL_OUTPUT_STREAM() int64 {
    NullOutputStream__clinit()
    return NullOutputStream__sv_NULL_OUTPUT_STREAM
    return 0
}
func NullOutputStream__sset_NULL_OUTPUT_STREAM(v int64) int64 {
    NullOutputStream__clinit()
    NullOutputStream__sv_NULL_OUTPUT_STREAM = v
    return v
    return 0
}
func NullOutputStream__clinit() int64 {
    if (NullOutputStream__sinit != 0) {
        return 0
    }
    NullOutputStream__sinit = 1
    OutputStream__clinit()
    NullOutputStream__sv_NULL_OUTPUT_STREAM = NullOutputStream__new_0()
    return 0
    return 0
}
func NullOutputStream__initFields(this int64) int64 {
    return 0
    return 0
}
func NullOutputStream__init_0(this int64) int64 {
    OutputStream__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullOutputStream__initFields(this)
    return 0
}
func NullOutputStream__new_0() int64 {
    NullOutputStream__clinit()
    var this int64 = jnew(jcid_NullOutputStream, jsize_NullOutputStream)
    _ = this
    NullOutputStream__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullOutputStream__m_write_1__pI(this int64, p_b int64) int64 {
    var l_b int64 = p_b
    _ = l_b
    return 0
    return 0
}
func NullOutputStream__m_write_3__pAII(this int64, p_b int64, p_off int64, p_len int64) int64 {
    var l_b int64 = p_b
    _ = l_b
    var l_off int64 = p_off
    _ = l_off
    var l_len int64 = p_len
    _ = l_len
    return 0
    return 0
}
func NullOutputStream__m_close_0(this int64) int64 {
    return 0
    return 0
}

