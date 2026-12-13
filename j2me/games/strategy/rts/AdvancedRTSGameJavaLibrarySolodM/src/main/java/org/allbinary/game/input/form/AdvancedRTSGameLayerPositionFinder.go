// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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

// jclass AdvancedRTSGameLayerPositionFinder extends Object implements LayerPositionFinderInterface
var AdvancedRTSGameLayerPositionFinder__sinit int64 = 0
var AdvancedRTSGameLayerPositionFinder__sv_instance int64 = 0
func AdvancedRTSGameLayerPositionFinder__sget_instance() int64 {
    AdvancedRTSGameLayerPositionFinder__clinit()
    return AdvancedRTSGameLayerPositionFinder__sv_instance
    return 0
}
func AdvancedRTSGameLayerPositionFinder__sset_instance(v int64) int64 {
    AdvancedRTSGameLayerPositionFinder__clinit()
    AdvancedRTSGameLayerPositionFinder__sv_instance = v
    return v
    return 0
}
func AdvancedRTSGameLayerPositionFinder__clinit() int64 {
    if (AdvancedRTSGameLayerPositionFinder__sinit != 0) {
        return 0
    }
    AdvancedRTSGameLayerPositionFinder__sinit = 1
    Object__clinit()
    AdvancedRTSGameLayerPositionFinder__sv_instance = AdvancedRTSGameLayerPositionFinder__new_0()
    return 0
    return 0
}
func AdvancedRTSGameLayerPositionFinder__initFields(this int64) int64 {
    return 0
    return 0
}
func AdvancedRTSGameLayerPositionFinder__s_getInstance_0() int64 {
    AdvancedRTSGameLayerPositionFinder__clinit()
        return AdvancedRTSGameLayerPositionFinder__sget_instance()
    return 0
    return 0
}
func AdvancedRTSGameLayerPositionFinder__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AdvancedRTSGameLayerPositionFinder__initFields(this)
    return 0
    return 0
}
func AdvancedRTSGameLayerPositionFinder__new_0() int64 {
    AdvancedRTSGameLayerPositionFinder__clinit()
    var this int64 = jnew(jcid_AdvancedRTSGameLayerPositionFinder, jsize_AdvancedRTSGameLayerPositionFinder)
    _ = this
    AdvancedRTSGameLayerPositionFinder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AdvancedRTSGameLayerPositionFinder__m_getLayerInterface_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_layerInterface int64 = jm_getLayerInterface_1__hO__xGeographicMapCellPosition(DropCellPositionHistory__s_getInstance_0(), l_geographicMapCellPosition)
        _ = l_layerInterface
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_layerInterface == AllBinaryLayer__sget_NULL_ALLBINARY_LAYER())) {
            l_layerInterface = jm_getLayerInterface_1__hO__xGeographicMapCellPosition(WaypointCellPositionHistory__s_getInstance_0(), l_geographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        return l_layerInterface
    return 0
    return 0
}

