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
// jpackage org.allbinary.game.layer

// jclass TiledLayerUtil extends Object
var TiledLayerUtil__sinit int64 = 0
var TiledLayerUtil__sv_instance int64 = 0
func TiledLayerUtil__sget_instance() int64 {
    TiledLayerUtil__clinit()
    return TiledLayerUtil__sv_instance
    return 0
}
func TiledLayerUtil__sset_instance(v int64) int64 {
    TiledLayerUtil__clinit()
    TiledLayerUtil__sv_instance = v
    return v
    return 0
}
func TiledLayerUtil__clinit() int64 {
    if (TiledLayerUtil__sinit != 0) {
        return 0
    }
    TiledLayerUtil__sinit = 1
    Object__clinit()
    TiledLayerUtil__sv_instance = TiledLayerUtil__new_0()
    return 0
    return 0
}
func TiledLayerUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func TiledLayerUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TiledLayerUtil__initFields(this)
    return 0
}
func TiledLayerUtil__new_0() int64 {
    TiledLayerUtil__clinit()
    var this int64 = jnew(jcid_TiledLayerUtil, jsize_TiledLayerUtil)
    _ = this
    TiledLayerUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TiledLayerUtil__s_getInstance_0() int64 {
    TiledLayerUtil__clinit()
        return TiledLayerUtil__sget_instance()
    return 0
    return 0
}
func TiledLayerUtil__m_keepOnBorderdMapX_4__pOIII(this int64, p_terrainTiledLayer int64, p_x int64, p_width int64, p_mapBorderBufferWidth int64) int64 {
    var l_terrainTiledLayer int64 = p_terrainTiledLayer
    _ = l_terrainTiledLayer
    var l_x int64 = p_x
    _ = l_x
    var l_width int64 = p_width
    _ = l_width
    var l_mapBorderBufferWidth int64 = p_mapBorderBufferWidth
    _ = l_mapBorderBufferWidth
        var l_newX int64 = l_x
        _ = l_newX
        var l_maxRight int64 = ji(ji(jm_getWidth_0(l_terrainTiledLayer) - l_width) - l_mapBorderBufferWidth)
        _ = l_maxRight
        if (jexc != 0) {
    return 0
    }
        if jt(jb(ji(l_x + l_width) > l_maxRight)) {
            l_newX = l_maxRight
        }
        if jt(jb(l_x < l_mapBorderBufferWidth)) {
            l_newX = l_mapBorderBufferWidth
        }
        return l_newX
    return 0
    return 0
}
func TiledLayerUtil__m_keepOnBorderdMapY_4__pOIII(this int64, p_terrainTiledLayer int64, p_y int64, p_height int64, p_mapBorderBufferHeight int64) int64 {
    var l_terrainTiledLayer int64 = p_terrainTiledLayer
    _ = l_terrainTiledLayer
    var l_y int64 = p_y
    _ = l_y
    var l_height int64 = p_height
    _ = l_height
    var l_mapBorderBufferHeight int64 = p_mapBorderBufferHeight
    _ = l_mapBorderBufferHeight
        var l_newY int64 = l_y
        _ = l_newY
        var l_maxBottom int64 = ji(ji(jm_getHeight_0(l_terrainTiledLayer) - l_height) - l_mapBorderBufferHeight)
        _ = l_maxBottom
        if (jexc != 0) {
    return 0
    }
        if jt(jb(ji(l_y + l_height) > l_maxBottom)) {
            l_newY = l_maxBottom
        }
        if jt(jb(l_y < l_mapBorderBufferHeight)) {
            l_newY = l_mapBorderBufferHeight
        }
        return l_newY
    return 0
    return 0
}
func TiledLayerUtil__m_keepOnMapX_3__pOII(this int64, p_terrainTiledLayer int64, p_x int64, p_width int64) int64 {
    var l_terrainTiledLayer int64 = p_terrainTiledLayer
    _ = l_terrainTiledLayer
    var l_x int64 = p_x
    _ = l_x
    var l_width int64 = p_width
    _ = l_width
        var l_newX int64 = l_x
        _ = l_newX
        var l_maxRight int64 = ji(jm_getWidth_0(l_terrainTiledLayer) - l_width)
        _ = l_maxRight
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_x >= l_maxRight)) {
            l_newX = l_maxRight
        }
        if jt(jb(l_x < 0)) {
            l_newX = 0
        }
        return l_newX
    return 0
    return 0
}
func TiledLayerUtil__m_keepOnMapY_3__pOII(this int64, p_terrainTiledLayer int64, p_y int64, p_height int64) int64 {
    var l_terrainTiledLayer int64 = p_terrainTiledLayer
    _ = l_terrainTiledLayer
    var l_y int64 = p_y
    _ = l_y
    var l_height int64 = p_height
    _ = l_height
        var l_newY int64 = l_y
        _ = l_newY
        var l_maxBottom int64 = ji(jm_getHeight_0(l_terrainTiledLayer) - l_height)
        _ = l_maxBottom
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_y >= l_maxBottom)) {
            l_newY = l_maxBottom
        }
        if jt(jb(l_y < 0)) {
            l_newY = 0
        }
        return l_newY
    return 0
    return 0
}

