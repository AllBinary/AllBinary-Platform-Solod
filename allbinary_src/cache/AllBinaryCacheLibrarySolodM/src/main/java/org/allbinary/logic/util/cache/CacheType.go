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

// jclass CacheType extends Object
// jfield CacheType vendor type
var CacheType__sinit int64 = 0
func CacheType__clinit() int64 {
    if (CacheType__sinit != 0) {
        return 0
    }
    CacheType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CacheType__initFields(this int64) int64 {
    return 0
    return 0
}
func CacheType__init_2(this int64, p_vendor int64, p_type int64) int64 {
    var l_vendor int64 = p_vendor
    _ = l_vendor
    var l_type int64 = p_type
    _ = l_type
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CacheType__initFields(this)
        CacheType__uset_vendor(this, l_vendor)
        CacheType__uset_type(this, l_type)
    return 0
    return 0
}
func CacheType__new_2(p_vendor int64, p_type int64) int64 {
    CacheType__clinit()
    var this int64 = jnew(jcid_CacheType, jsize_CacheType)
    _ = this
    CacheType__init_2(this, p_vendor, p_type)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CacheType__m_getVendor_0(this int64) int64 {
        return CacheType__uget_vendor(this)
    return 0
    return 0
}
func CacheType__m_getType_0(this int64) int64 {
        return CacheType__uget_type(this)
    return 0
    return 0
}
func CacheType__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d5c05fcb0d6f, "CacheType: Vendor: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1(l_stringBuffer, jr_strOf(jm_getVendor_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5f9af21e682a, " Type: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1(l_stringBuffer, jr_strOf(jm_getType_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_d5c05fcb0d6f int64 = 0
var jls_5f9af21e682a int64 = 0

