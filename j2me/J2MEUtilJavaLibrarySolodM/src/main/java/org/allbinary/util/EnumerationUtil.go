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
// jpackage org.allbinary.util

// jclass EnumerationUtil extends Object
var EnumerationUtil__sinit int64 = 0
var EnumerationUtil__sv_instance int64 = 0
func EnumerationUtil__sget_instance() int64 {
    EnumerationUtil__clinit()
    return EnumerationUtil__sv_instance
    return 0
}
func EnumerationUtil__sset_instance(v int64) int64 {
    EnumerationUtil__clinit()
    EnumerationUtil__sv_instance = v
    return v
    return 0
}
func EnumerationUtil__clinit() int64 {
    if (EnumerationUtil__sinit != 0) {
        return 0
    }
    EnumerationUtil__sinit = 1
    Object__clinit()
    EnumerationUtil__sv_instance = EnumerationUtil__new_0()
    return 0
    return 0
}
func EnumerationUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func EnumerationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return EnumerationUtil__initFields(this)
    return 0
}
func EnumerationUtil__new_0() int64 {
    EnumerationUtil__clinit()
    var this int64 = jnew(jcid_EnumerationUtil, jsize_EnumerationUtil)
    _ = this
    EnumerationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func EnumerationUtil__s_getInstance_0() int64 {
    EnumerationUtil__clinit()
        return EnumerationUtil__sget_instance()
    return 0
    return 0
}
func EnumerationUtil__m_hasMoreElements_1__pO(this int64, p_enumeration int64) int64 {
    var l_enumeration int64 = p_enumeration
    _ = l_enumeration
        return jm_hasMoreElements_0(l_enumeration)
    return 0
    return 0
}
func EnumerationUtil__m_nextElement_1__pO(this int64, p_enumeration int64) int64 {
    var l_enumeration int64 = p_enumeration
    _ = l_enumeration
        return jm_nextElement_0(l_enumeration)
    return 0
    return 0
}
func EnumerationUtil__m_getAsArray_1__pO(this int64, p_enumeration int64) int64 {
    var l_enumeration int64 = p_enumeration
    _ = l_enumeration
        var l_basicArrayList int64 = BasicArrayListD__new_0()
        _ = l_basicArrayList
        if (jexc != 0) {
    return 0
    }
        for jt(jm_hasMoreElements_1__hO__xEnumeration(this, l_enumeration)) {
            jm_add_1__hO(l_basicArrayList, jm_nextElement_1__hO__xEnumeration(this, l_enumeration))
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toArray_0(l_basicArrayList)
    return 0
    return 0
}

