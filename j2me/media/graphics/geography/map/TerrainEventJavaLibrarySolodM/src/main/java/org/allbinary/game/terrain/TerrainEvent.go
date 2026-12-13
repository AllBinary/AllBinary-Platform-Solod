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
// jpackage org.allbinary.game.terrain

// jclass TerrainEvent extends AllBinaryEventObject
// jfield TerrainEvent basicTerrainInfo
var TerrainEvent__sinit int64 = 0
func TerrainEvent__clinit() int64 {
    if (TerrainEvent__sinit != 0) {
        return 0
    }
    TerrainEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func TerrainEvent__initFields(this int64) int64 {
    TerrainEvent__uset_basicTerrainInfo(this, BasicTerrainInfo__sget_NULL_BASIC_TERRAIN_INFO())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TerrainEvent__init_1(this int64, p_basicTerrainInfo int64) int64 {
    var l_basicTerrainInfo int64 = p_basicTerrainInfo
    _ = l_basicTerrainInfo
        AllBinaryEventObject__init_1(this, l_basicTerrainInfo)
        if (jexc != 0) {
    return 0
    }
        TerrainEvent__initFields(this)
        jm_setBasicTerrainInfo_1__hO(this, TerrainEvent__uget_basicTerrainInfo(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainEvent__new_1(p_basicTerrainInfo int64) int64 {
    TerrainEvent__clinit()
    var this int64 = jnew(jcid_TerrainEvent, jsize_TerrainEvent)
    _ = this
    TerrainEvent__init_1(this, p_basicTerrainInfo)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TerrainEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9c3849d52d60, "TerrainEvent: \x0a"))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c448ece3600b, "LayerInterface: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(TerrainEvent__uget_basicTerrainInfo(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func TerrainEvent__m_getBasicTerrainInfo_0(this int64) int64 {
        return TerrainEvent__uget_basicTerrainInfo(this)
    return 0
    return 0
}
func TerrainEvent__m_setBasicTerrainInfo_1__pO(this int64, p_basicTerrainInfo int64) int64 {
    var l_basicTerrainInfo int64 = p_basicTerrainInfo
    _ = l_basicTerrainInfo
        TerrainEvent__uset_basicTerrainInfo(this, l_basicTerrainInfo)
    return 0
    return 0
}
func TerrainEvent__m_setBasicTerrainInfoForCircularStaticPool_1__pO(this int64, p_basicTerrainInfo int64) int64 {
    var l_basicTerrainInfo int64 = p_basicTerrainInfo
    _ = l_basicTerrainInfo
        TerrainEvent__uset_basicTerrainInfo(this, l_basicTerrainInfo)
    return 0
    return 0
}
var jls_9c3849d52d60 int64 = 0
var jls_c448ece3600b int64 = 0

