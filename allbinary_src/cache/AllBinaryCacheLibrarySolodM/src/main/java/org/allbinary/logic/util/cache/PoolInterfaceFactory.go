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

// jclass PoolInterfaceFactory extends Object
var PoolInterfaceFactory__sinit int64 = 0
func PoolInterfaceFactory__clinit() int64 {
    if (PoolInterfaceFactory__sinit != 0) {
        return 0
    }
    PoolInterfaceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PoolInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func PoolInterfaceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PoolInterfaceFactory__initFields(this)
    return 0
    return 0
}
func PoolInterfaceFactory__new_0() int64 {
    PoolInterfaceFactory__clinit()
    var this int64 = jnew(jcid_PoolInterfaceFactory, jsize_PoolInterfaceFactory)
    _ = this
    PoolInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PoolInterfaceFactory__s_getInstance_3__pOOO(p_cacheableInterfaceFactoryInterface int64, p_poolType int64, p_cachePolicy int64) int64 {
    PoolInterfaceFactory__clinit()
    var l_cacheableInterfaceFactoryInterface int64 = p_cacheableInterfaceFactoryInterface
    _ = l_cacheableInterfaceFactoryInterface
    var l_poolType int64 = p_poolType
    _ = l_poolType
    var l_cachePolicy int64 = p_cachePolicy
    _ = l_cachePolicy
        jthrow(Exception__new_1(jr_concat(jr_literal(&jls_e6cf17a05160, "No Such PoolType: "), jm_toString_0(l_poolType))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_e6cf17a05160 int64 = 0

