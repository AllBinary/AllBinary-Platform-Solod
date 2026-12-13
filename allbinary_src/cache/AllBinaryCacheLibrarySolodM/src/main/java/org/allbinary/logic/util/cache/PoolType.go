// 
// AllBinary Open License Version 1 
// Copyright (c) 2007 AllBinary 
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

// jclass PoolType extends Object
// jfield PoolType cacheType
var PoolType__sinit int64 = 0
func PoolType__clinit() int64 {
    if (PoolType__sinit != 0) {
        return 0
    }
    PoolType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PoolType__initFields(this int64) int64 {
    return 0
    return 0
}
func PoolType__init_1(this int64, p_cacheType int64) int64 {
    var l_cacheType int64 = p_cacheType
    _ = l_cacheType
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PoolType__initFields(this)
        PoolType__uset_cacheType(this, l_cacheType)
    return 0
    return 0
}
func PoolType__new_1(p_cacheType int64) int64 {
    PoolType__clinit()
    var this int64 = jnew(jcid_PoolType, jsize_PoolType)
    _ = this
    PoolType__init_1(this, p_cacheType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PoolType__m_getCacheType_0(this int64) int64 {
        return PoolType__uget_cacheType(this)
    return 0
    return 0
}
func PoolType__m_toString_0(this int64) int64 {
        var l_POOL_TYPE int64 = jr_literal(&jls_9be6441a87a1, "PoolType: ")
        _ = l_POOL_TYPE
        return jr_concat(l_POOL_TYPE, jm_toString_0(jm_getCacheType_0(this)))
    return 0
    return 0
}
var jls_9be6441a87a1 int64 = 0

