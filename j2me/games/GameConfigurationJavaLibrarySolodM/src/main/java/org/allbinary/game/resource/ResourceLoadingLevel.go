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
// jpackage org.allbinary.game.resource

// jclass ResourceLoadingLevel extends Object
// jfield ResourceLoadingLevel name level
var ResourceLoadingLevel__sinit int64 = 0
func ResourceLoadingLevel__clinit() int64 {
    if (ResourceLoadingLevel__sinit != 0) {
        return 0
    }
    ResourceLoadingLevel__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ResourceLoadingLevel__initFields(this int64) int64 {
    return 0
    return 0
}
func ResourceLoadingLevel__init_2(this int64, p_name int64, p_level int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_level int64 = p_level
    _ = l_level
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ResourceLoadingLevel__initFields(this)
        ResourceLoadingLevel__uset_name(this, l_name)
        ResourceLoadingLevel__uset_level(this, l_level)
    return 0
    return 0
}
func ResourceLoadingLevel__new_2(p_name int64, p_level int64) int64 {
    ResourceLoadingLevel__clinit()
    var this int64 = jnew(jcid_ResourceLoadingLevel, jsize_ResourceLoadingLevel)
    _ = this
    ResourceLoadingLevel__init_2(this, p_name, p_level)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ResourceLoadingLevel__m_getLevel_0(this int64) int64 {
        return ResourceLoadingLevel__uget_level(this)
    return 0
    return 0
}
func ResourceLoadingLevel__m_getName_0(this int64) int64 {
        return ResourceLoadingLevel__uget_name(this)
    return 0
    return 0
}

