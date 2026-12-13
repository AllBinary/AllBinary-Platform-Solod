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

// jclass TileLayerItem extends ABCustomItem implements ABCustomItemInterface
// jfield TileLayerItem tiledLayer
var TileLayerItem__sinit int64 = 0
func TileLayerItem__clinit() int64 {
    if (TileLayerItem__sinit != 0) {
        return 0
    }
    TileLayerItem__sinit = 1
    ABCustomItem__clinit()
    return 0
    return 0
}
func TileLayerItem__initFields(this int64) int64 {
    return 0
    return 0
}
func TileLayerItem__init_6(this int64, p_label int64, p_tiledLayer int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
    var l_layout int64 = p_layout
    _ = l_layout
    var l_altText int64 = p_altText
    _ = l_altText
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ABCustomItem__init_3(this, l_label, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        TileLayerItem__initFields(this)
        TileLayerItem__uset_tiledLayer(this, l_tiledLayer)
    return 0
    return 0
}
func TileLayerItem__new_6(p_label int64, p_tiledLayer int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    TileLayerItem__clinit()
    var this int64 = jnew(jcid_TileLayerItem, jsize_TileLayerItem)
    _ = this
    TileLayerItem__init_6(this, p_label, p_tiledLayer, p_layout, p_altText, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TileLayerItem__m_setOwner_1__pO(this int64, p_owner int64) int64 {
    var l_owner int64 = p_owner
    _ = l_owner
    return 0
    return 0
}
func TileLayerItem__m_getMinimumWidth_0(this int64) int64 {
        return jm_getWidth_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_getMinimumHeight_0(this int64) int64 {
        return jm_getHeight_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_getMinContentHeight_0(this int64) int64 {
        return jm_getHeight_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_getMinContentWidth_0(this int64) int64 {
        return jm_getWidth_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_getPrefContentHeight_1__pI(this int64, p_width int64) int64 {
    var l_width int64 = p_width
    _ = l_width
        return jm_getHeight_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_getPrefContentWidth_1__pI(this int64, p_height int64) int64 {
    var l_height int64 = p_height
    _ = l_height
        return jm_getWidth_0(TileLayerItem__uget_tiledLayer(this))
    return 0
    return 0
}
func TileLayerItem__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setPosition_3__hIII(TileLayerItem__uget_tiledLayer(this), l_x, l_y, jm_getZP_0(TileLayerItem__uget_tiledLayer(this)))
        if (jexc != 0) {
    return 0
    }
        jm_paint_1__hO__xGraphics(TileLayerItem__uget_tiledLayer(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TileLayerItem__m_paintUnselected_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    return 0
    return 0
}
func TileLayerItem__m_getLabel_0(this int64) int64 {
        return ABCustomItem__m_getLabel_0(this)
    return 0
    return 0
}

