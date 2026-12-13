// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass PlayerOwnedRTSLayers extends Object
// jfield PlayerOwnedRTSLayers rtsLayerList
var PlayerOwnedRTSLayers__sinit int64 = 0
func PlayerOwnedRTSLayers__clinit() int64 {
    if (PlayerOwnedRTSLayers__sinit != 0) {
        return 0
    }
    PlayerOwnedRTSLayers__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PlayerOwnedRTSLayers__initFields(this int64) int64 {
    PlayerOwnedRTSLayers__uset_rtsLayerList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlayerOwnedRTSLayers__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PlayerOwnedRTSLayers__initFields(this)
    return 0
}
func PlayerOwnedRTSLayers__new_0() int64 {
    PlayerOwnedRTSLayers__clinit()
    var this int64 = jnew(jcid_PlayerOwnedRTSLayers, jsize_PlayerOwnedRTSLayers)
    _ = this
    PlayerOwnedRTSLayers__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerOwnedRTSLayers__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ed523e40d163, "All: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(PlayerOwnedRTSLayers__uget_rtsLayerList(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_ed523e40d163 int64 = 0

