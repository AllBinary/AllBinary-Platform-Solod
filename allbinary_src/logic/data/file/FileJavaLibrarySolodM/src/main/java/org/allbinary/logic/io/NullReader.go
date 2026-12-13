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

// jclass NullReader extends Reader
var NullReader__sinit int64 = 0
var NullReader__sv_NULL_READER int64 = 0
func NullReader__sget_NULL_READER() int64 {
    NullReader__clinit()
    return NullReader__sv_NULL_READER
    return 0
}
func NullReader__sset_NULL_READER(v int64) int64 {
    NullReader__clinit()
    NullReader__sv_NULL_READER = v
    return v
    return 0
}
func NullReader__clinit() int64 {
    if (NullReader__sinit != 0) {
        return 0
    }
    NullReader__sinit = 1
    Reader__clinit()
    NullReader__sv_NULL_READER = NullReader__new_0()
    return 0
    return 0
}
func NullReader__initFields(this int64) int64 {
    return 0
    return 0
}
func NullReader__init_0(this int64) int64 {
    Reader__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullReader__initFields(this)
    return 0
}
func NullReader__new_0() int64 {
    NullReader__clinit()
    var this int64 = jnew(jcid_NullReader, jsize_NullReader)
    _ = this
    NullReader__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullReader__m_read_0(this int64) int64 {
        return (-1)
    return 0
    return 0
}
func NullReader__m_read_3__pAII(this int64, p_cbuf int64, p_off int64, p_len int64) int64 {
    var l_cbuf int64 = p_cbuf
    _ = l_cbuf
    var l_off int64 = p_off
    _ = l_off
    var l_len int64 = p_len
    _ = l_len
        return (-1)
    return 0
    return 0
}
func NullReader__m_ready_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func NullReader__m_skip_1__pL(this int64, p_n int64) int64 {
    var l_n int64 = p_n
    _ = l_n
        return 0
    return 0
    return 0
}
func NullReader__m_close_0(this int64) int64 {
    return 0
    return 0
}

