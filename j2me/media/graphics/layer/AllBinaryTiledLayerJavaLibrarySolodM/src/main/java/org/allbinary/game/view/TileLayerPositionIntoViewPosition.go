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
// jpackage org.allbinary.game.view

// jclass TileLayerPositionIntoViewPosition extends ViewPosition
// jfield TileLayerPositionIntoViewPosition tiledLayer
var TileLayerPositionIntoViewPosition__sinit int64 = 0
func TileLayerPositionIntoViewPosition__clinit() int64 {
    if (TileLayerPositionIntoViewPosition__sinit != 0) {
        return 0
    }
    TileLayerPositionIntoViewPosition__sinit = 1
    ViewPosition__clinit()
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__initFields(this int64) int64 {
    TileLayerPositionIntoViewPosition__uset_tiledLayer(this, NullLayer__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__init_0(this int64) int64 {
        ViewPosition__init_3(this, 0, 0, 0)
        if (jexc != 0) {
    return 0
    }
        TileLayerPositionIntoViewPosition__initFields(this)
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__new_0() int64 {
    TileLayerPositionIntoViewPosition__clinit()
    var this int64 = jnew(jcid_TileLayerPositionIntoViewPosition, jsize_TileLayerPositionIntoViewPosition)
    _ = this
    TileLayerPositionIntoViewPosition__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TileLayerPositionIntoViewPosition__m_getX_0(this int64) int64 {
        return ji(ViewPosition__m_getX_0(this) - jm_getXP_0(TileLayerPositionIntoViewPosition__uget_tiledLayer(this)))
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__m_getY_0(this int64) int64 {
        return ji(ViewPosition__m_getY_0(this) - jm_getYP_0(TileLayerPositionIntoViewPosition__uget_tiledLayer(this)))
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__m_getZ_0(this int64) int64 {
        return ji(ViewPosition__m_getZ_0(this) - jm_getZP_0(TileLayerPositionIntoViewPosition__uget_tiledLayer(this)))
    return 0
    return 0
}
func TileLayerPositionIntoViewPosition__m_setTiledLayer_1__pO(this int64, p_tiledLayer int64) int64 {
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
        TileLayerPositionIntoViewPosition__uset_tiledLayer(this, l_tiledLayer)
    return 0
    return 0
}

