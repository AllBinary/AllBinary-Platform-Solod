// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.logic

// jclass ABSystemWrapper extends Object
var ABSystemWrapper__sinit int64 = 0
var ABSystemWrapper__sv_instance int64 = 0
func ABSystemWrapper__sget_instance() int64 {
    ABSystemWrapper__clinit()
    return ABSystemWrapper__sv_instance
    return 0
}
func ABSystemWrapper__sset_instance(v int64) int64 {
    ABSystemWrapper__clinit()
    ABSystemWrapper__sv_instance = v
    return v
    return 0
}
func ABSystemWrapper__clinit() int64 {
    if (ABSystemWrapper__sinit != 0) {
        return 0
    }
    ABSystemWrapper__sinit = 1
    Object__clinit()
    ABSystemWrapper__sv_instance = ABSystemWrapper__new_0()
    return 0
    return 0
}
func ABSystemWrapper__initFields(this int64) int64 {
    return 0
    return 0
}
func ABSystemWrapper__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ABSystemWrapper__initFields(this)
    return 0
}
func ABSystemWrapper__new_0() int64 {
    ABSystemWrapper__clinit()
    var this int64 = jnew(jcid_ABSystemWrapper, jsize_ABSystemWrapper)
    _ = this
    ABSystemWrapper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ABSystemWrapper__s_getInstance_0() int64 {
    ABSystemWrapper__clinit()
        return ABSystemWrapper__sget_instance()
    return 0
    return 0
}
func ABSystemWrapper__m_arraycopy_5__pOIOII(this int64, p_src int64, p_srcPos int64, p_dest int64, p_destPos int64, p_length int64) int64 {
    var l_src int64 = p_src
    _ = l_src
    var l_srcPos int64 = p_srcPos
    _ = l_srcPos
    var l_dest int64 = p_dest
    _ = l_dest
    var l_destPos int64 = p_destPos
    _ = l_destPos
    var l_length int64 = p_length
    _ = l_length
        jr_arraycopy(l_src, l_srcPos, l_dest, l_destPos, l_length)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ABSystemWrapper__m_currentTimeMillis_0(this int64) int64 {
        return System__s_currentTimeMillis_0()
    return 0
    return 0
}

