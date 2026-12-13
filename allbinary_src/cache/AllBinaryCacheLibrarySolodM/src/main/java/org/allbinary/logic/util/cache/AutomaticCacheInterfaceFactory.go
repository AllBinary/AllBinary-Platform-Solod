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

// jclass AutomaticCacheInterfaceFactory extends Object
var AutomaticCacheInterfaceFactory__sinit int64 = 0
func AutomaticCacheInterfaceFactory__clinit() int64 {
    if (AutomaticCacheInterfaceFactory__sinit != 0) {
        return 0
    }
    AutomaticCacheInterfaceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AutomaticCacheInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func AutomaticCacheInterfaceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AutomaticCacheInterfaceFactory__initFields(this)
    return 0
    return 0
}
func AutomaticCacheInterfaceFactory__new_0() int64 {
    AutomaticCacheInterfaceFactory__clinit()
    var this int64 = jnew(jcid_AutomaticCacheInterfaceFactory, jsize_AutomaticCacheInterfaceFactory)
    _ = this
    AutomaticCacheInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AutomaticCacheInterfaceFactory__s_getInstance_3__pOOO(p_cacheableInterfaceFactoryInterface int64, p_cacheType int64, p_cachePolicy int64) int64 {
    AutomaticCacheInterfaceFactory__clinit()
    var l_cacheableInterfaceFactoryInterface int64 = p_cacheableInterfaceFactoryInterface
    _ = l_cacheableInterfaceFactoryInterface
    var l_cacheType int64 = p_cacheType
    _ = l_cacheType
    var l_cachePolicy int64 = p_cachePolicy
    _ = l_cachePolicy
        jthrow(Exception__new_1(jr_concat(jr_literal(&jls_f114b3b9e4da, "No such "), jm_toString_0(l_cacheType))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_f114b3b9e4da int64 = 0

