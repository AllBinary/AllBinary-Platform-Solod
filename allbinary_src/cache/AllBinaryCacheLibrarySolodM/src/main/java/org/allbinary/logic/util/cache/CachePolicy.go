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
// jpackage org.allbinary.logic.util.cache

// jclass CachePolicy extends Object
// jfield CachePolicy name maxTime maxSize
var CachePolicy__sinit int64 = 0
func CachePolicy__clinit() int64 {
    if (CachePolicy__sinit != 0) {
        return 0
    }
    CachePolicy__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CachePolicy__initFields(this int64) int64 {
    return 0
    return 0
}
func CachePolicy__init_3(this int64, p_name int64, p_maxTime int64, p_maxSize int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_maxTime int64 = p_maxTime
    _ = l_maxTime
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CachePolicy__initFields(this)
        CachePolicy__uset_name(this, l_name)
        jm_setMaxTime_1__hL(this, l_maxTime)
        if (jexc != 0) {
    return 0
    }
        jm_setMaxSize_1__hL(this, l_maxSize)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CachePolicy__new_3(p_name int64, p_maxTime int64, p_maxSize int64) int64 {
    CachePolicy__clinit()
    var this int64 = jnew(jcid_CachePolicy, jsize_CachePolicy)
    _ = this
    CachePolicy__init_3(this, p_name, p_maxTime, p_maxSize)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CachePolicy__m_getMaxTime_0(this int64) int64 {
        return CachePolicy__uget_maxTime(this)
    return 0
    return 0
}
func CachePolicy__m_setMaxTime_1__pL(this int64, p_maxTime int64) int64 {
    var l_maxTime int64 = p_maxTime
    _ = l_maxTime
        CachePolicy__uset_maxTime(this, l_maxTime)
    return 0
    return 0
}
func CachePolicy__m_getMaxSize_0(this int64) int64 {
        return CachePolicy__uget_maxSize(this)
    return 0
    return 0
}
func CachePolicy__m_setMaxSize_1__pL(this int64, p_maxSize int64) int64 {
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
        CachePolicy__uset_maxSize(this, l_maxSize)
    return 0
    return 0
}
func CachePolicy__m_getName_0(this int64) int64 {
        return CachePolicy__uget_name(this)
    return 0
    return 0
}

