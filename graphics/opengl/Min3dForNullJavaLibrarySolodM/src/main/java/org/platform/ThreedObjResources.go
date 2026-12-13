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
// jpackage org.platform

// jclass ThreedObjResources extends Object
// jfield ThreedObjResources hashtable
var ThreedObjResources__sinit int64 = 0
var ThreedObjResources__sv_instance int64 = 0
func ThreedObjResources__sget_instance() int64 {
    ThreedObjResources__clinit()
    return ThreedObjResources__sv_instance
    return 0
}
func ThreedObjResources__sset_instance(v int64) int64 {
    ThreedObjResources__clinit()
    ThreedObjResources__sv_instance = v
    return v
    return 0
}
func ThreedObjResources__clinit() int64 {
    if (ThreedObjResources__sinit != 0) {
        return 0
    }
    ThreedObjResources__sinit = 1
    Object__clinit()
    ThreedObjResources__sv_instance = ThreedObjResources__new_0()
    return 0
    return 0
}
func ThreedObjResources__initFields(this int64) int64 {
    ThreedObjResources__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThreedObjResources__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThreedObjResources__initFields(this)
    return 0
}
func ThreedObjResources__new_0() int64 {
    ThreedObjResources__clinit()
    var this int64 = jnew(jcid_ThreedObjResources, jsize_ThreedObjResources)
    _ = this
    ThreedObjResources__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThreedObjResources__s_getInstance_0() int64 {
    ThreedObjResources__clinit()
        return ThreedObjResources__sget_instance()
    return 0
    return 0
}
func ThreedObjResources__m_get_1__pS(this int64, p_resourceName int64) int64 {
    var l_resourceName int64 = p_resourceName
    _ = l_resourceName
        var l_resourceName2 int64 = jm_get_1__hS(ThreedObjResources__uget_hashtable(this), l_resourceName)
        _ = l_resourceName2
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_resourceName2 != 0)) {
            return l_resourceName2
        }
        return l_resourceName
    return 0
    return 0
}

