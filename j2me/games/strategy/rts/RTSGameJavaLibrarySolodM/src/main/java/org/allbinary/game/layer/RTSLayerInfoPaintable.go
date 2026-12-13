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

// jclass RTSLayerInfoPaintable extends InitUpdatePaintable
// jfield RTSLayerInfoPaintable initUpdatePaintable
var RTSLayerInfoPaintable__sinit int64 = 0
func RTSLayerInfoPaintable__clinit() int64 {
    if (RTSLayerInfoPaintable__sinit != 0) {
        return 0
    }
    RTSLayerInfoPaintable__sinit = 1
    InitUpdatePaintable__clinit()
    return 0
    return 0
}
func RTSLayerInfoPaintable__initFields(this int64) int64 {
    RTSLayerInfoPaintable__uset_initUpdatePaintable(this, NullInitUpdatePaintable__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RTSLayerInfoPaintable__init_0(this int64) int64 {
    InitUpdatePaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RTSLayerInfoPaintable__initFields(this)
    return 0
    return 0
}
func RTSLayerInfoPaintable__new_0() int64 {
    RTSLayerInfoPaintable__clinit()
    var this int64 = jnew(jcid_RTSLayerInfoPaintable, jsize_RTSLayerInfoPaintable)
    _ = this
    RTSLayerInfoPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RTSLayerInfoPaintable__m_update_0(this int64) int64 {
        jm_update_0(RTSLayerInfoPaintable__uget_initUpdatePaintable(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerInfoPaintable__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(RTSLayerInfoPaintable__uget_initUpdatePaintable(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RTSLayerInfoPaintable__m_updateRTSLayerInfoInit_1__pO(this int64, p_hudPaintable int64) int64 {
    var l_hudPaintable int64 = p_hudPaintable
    _ = l_hudPaintable
        RTSLayerInfoPaintable__uset_initUpdatePaintable(this, l_hudPaintable)
    return 0
    return 0
}
func RTSLayerInfoPaintable__m_updateRTSLayerInfoSelection_1__pO(this int64, p_hudPaintable int64) int64 {
    var l_hudPaintable int64 = p_hudPaintable
    _ = l_hudPaintable
        jm_updateSelectionInfo_0(l_hudPaintable)
        if (jexc != 0) {
    return 0
    }
        RTSLayerInfoPaintable__uset_initUpdatePaintable(this, l_hudPaintable)
    return 0
    return 0
}

