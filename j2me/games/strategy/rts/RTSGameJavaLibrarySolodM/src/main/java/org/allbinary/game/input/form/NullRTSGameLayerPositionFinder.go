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
// jpackage org.allbinary.game.input.form

// jclass NullRTSGameLayerPositionFinder extends Object implements LayerPositionFinderInterface
var NullRTSGameLayerPositionFinder__sinit int64 = 0
var NullRTSGameLayerPositionFinder__sv_instance int64 = 0
func NullRTSGameLayerPositionFinder__sget_instance() int64 {
    NullRTSGameLayerPositionFinder__clinit()
    return NullRTSGameLayerPositionFinder__sv_instance
    return 0
}
func NullRTSGameLayerPositionFinder__sset_instance(v int64) int64 {
    NullRTSGameLayerPositionFinder__clinit()
    NullRTSGameLayerPositionFinder__sv_instance = v
    return v
    return 0
}
func NullRTSGameLayerPositionFinder__clinit() int64 {
    if (NullRTSGameLayerPositionFinder__sinit != 0) {
        return 0
    }
    NullRTSGameLayerPositionFinder__sinit = 1
    Object__clinit()
    NullRTSGameLayerPositionFinder__sv_instance = NullRTSGameLayerPositionFinder__new_0()
    return 0
    return 0
}
func NullRTSGameLayerPositionFinder__initFields(this int64) int64 {
    return 0
    return 0
}
func NullRTSGameLayerPositionFinder__s_getInstance_0() int64 {
    NullRTSGameLayerPositionFinder__clinit()
        return NullRTSGameLayerPositionFinder__sget_instance()
    return 0
    return 0
}
func NullRTSGameLayerPositionFinder__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullRTSGameLayerPositionFinder__initFields(this)
    return 0
    return 0
}
func NullRTSGameLayerPositionFinder__new_0() int64 {
    NullRTSGameLayerPositionFinder__clinit()
    var this int64 = jnew(jcid_NullRTSGameLayerPositionFinder, jsize_NullRTSGameLayerPositionFinder)
    _ = this
    NullRTSGameLayerPositionFinder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullRTSGameLayerPositionFinder__m_getLayerInterface_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_layerInterface int64 = jm_getLayerInterface_1__hO__xGeographicMapCellPosition(DropCellPositionHistory__s_getInstance_0(), l_geographicMapCellPosition)
        _ = l_layerInterface
        if (jexc != 0) {
    return 0
    }
        return l_layerInterface
    return 0
    return 0
}

