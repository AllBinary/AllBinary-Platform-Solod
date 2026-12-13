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

// jclass NullWriter extends Writer
var NullWriter__sinit int64 = 0
var NullWriter__sv_NULL_WRITER int64 = 0
func NullWriter__sget_NULL_WRITER() int64 {
    NullWriter__clinit()
    return NullWriter__sv_NULL_WRITER
    return 0
}
func NullWriter__sset_NULL_WRITER(v int64) int64 {
    NullWriter__clinit()
    NullWriter__sv_NULL_WRITER = v
    return v
    return 0
}
func NullWriter__clinit() int64 {
    if (NullWriter__sinit != 0) {
        return 0
    }
    NullWriter__sinit = 1
    Writer__clinit()
    NullWriter__sv_NULL_WRITER = NullWriter__new_0()
    return 0
    return 0
}
func NullWriter__initFields(this int64) int64 {
    return 0
    return 0
}
func NullWriter__init_0(this int64) int64 {
    Writer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullWriter__initFields(this)
    return 0
}
func NullWriter__new_0() int64 {
    NullWriter__clinit()
    var this int64 = jnew(jcid_NullWriter, jsize_NullWriter)
    _ = this
    NullWriter__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullWriter__m_write_1__pI(this int64, p_c int64) int64 {
    var l_c int64 = p_c
    _ = l_c
    return 0
    return 0
}
func NullWriter__m_write_3__pAII(this int64, p_cbuf int64, p_off int64, p_len int64) int64 {
    var l_cbuf int64 = p_cbuf
    _ = l_cbuf
    var l_off int64 = p_off
    _ = l_off
    var l_len int64 = p_len
    _ = l_len
    return 0
    return 0
}
func NullWriter__m_write_1__pS(this int64, p_str int64) int64 {
    var l_str int64 = p_str
    _ = l_str
    return 0
    return 0
}
func NullWriter__m_write_3__pSII(this int64, p_str int64, p_off int64, p_len int64) int64 {
    var l_str int64 = p_str
    _ = l_str
    var l_off int64 = p_off
    _ = l_off
    var l_len int64 = p_len
    _ = l_len
    return 0
    return 0
}
func NullWriter__m_flush_0(this int64) int64 {
    return 0
    return 0
}
func NullWriter__m_close_0(this int64) int64 {
    return 0
    return 0
}

