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

// jclass AllBinaryJ2METiledLayer extends AllBinaryTiledLayer
// jfield AllBinaryJ2METiledLayer tiledLayerP debugColor font2
var AllBinaryJ2METiledLayer__sinit int64 = 0
func AllBinaryJ2METiledLayer__clinit() int64 {
    if (AllBinaryJ2METiledLayer__sinit != 0) {
        return 0
    }
    AllBinaryJ2METiledLayer__sinit = 1
    AllBinaryTiledLayer__clinit()
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__initFields(this int64) int64 {
    AllBinaryJ2METiledLayer__uset_font2(this, Font__s_getFont_3__hIII(Font__sget_FACE_SYSTEM(), Font__sget_STYLE_PLAIN(), 4))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__init_4(this int64, p_dataId int64, p_tiledLayer int64, p_mapTwoDArray int64, p_debugColor int64) int64 {
    var l_dataId int64 = p_dataId
    _ = l_dataId
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
    var l_mapTwoDArray int64 = p_mapTwoDArray
    _ = l_mapTwoDArray
    var l_debugColor int64 = p_debugColor
    _ = l_debugColor
        AllBinaryTiledLayer__init_5(this, l_dataId, jm_getWidth_0(l_tiledLayer), jm_getHeight_0(l_tiledLayer), jm_getCellWidth_0(l_tiledLayer), jm_getCellHeight_0(l_tiledLayer))
        if (jexc != 0) {
    return 0
    }
        AllBinaryJ2METiledLayer__initFields(this)
        AllBinaryJ2METiledLayer__uset_tiledLayerP(this, l_tiledLayer)
        AllBinaryJ2METiledLayer__uset_debugColor(this, l_debugColor)
        jm_setCells_1__hA(this, l_mapTwoDArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__new_4(p_dataId int64, p_tiledLayer int64, p_mapTwoDArray int64, p_debugColor int64) int64 {
    AllBinaryJ2METiledLayer__clinit()
    var this int64 = jnew(jcid_AllBinaryJ2METiledLayer, jsize_AllBinaryJ2METiledLayer)
    _ = this
    AllBinaryJ2METiledLayer__init_4(this, p_dataId, p_tiledLayer, p_mapTwoDArray, p_debugColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryJ2METiledLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_paint_1__hO__xGraphics(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_paintDebug_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        jm_setFont_1__hO(l_graphics, AllBinaryJ2METiledLayer__uget_font2(this))
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hI(l_graphics, AllBinaryJ2METiledLayer__uget_debugColor(this))
        if (jexc != 0) {
    return 0
    }
        var l_x int64 = jm_getX_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_x
        if (jexc != 0) {
    return 0
    }
        var l_y int64 = jm_getY_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_y
        if (jexc != 0) {
    return 0
    }
        var l_firstColumn int64 = 0
        _ = l_firstColumn
        var l_firstRow int64 = 0
        _ = l_firstRow
        var l_totalColumns int64 = jm_getColumns_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_totalColumns
        if (jexc != 0) {
    return 0
    }
        var l_totalRows int64 = jm_getRows_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_totalRows
        if (jexc != 0) {
    return 0
    }
        var l_x0 int64 = l_x
        _ = l_x0
        var l_tile int64 = 0
        _ = l_tile
        var l_tileHeight int64 = jm_getCellHeight_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_tileHeight
        if (jexc != 0) {
    return 0
    }
        var l_tileWidth int64 = jm_getCellWidth_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
        _ = l_tileWidth
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        {
            var l_rowIndex int64 = l_firstRow
        _ = l_rowIndex
            var jfirst_N70553 bool = true
_ = jfirst_N70553
            for {
                if (!jfirst_N70553) {
                    l_rowIndex = ji(l_rowIndex + 1)
                    l_y = ji(l_y + l_tileHeight)
                }
                jfirst_N70553 = false
                if (!jt(jb(l_rowIndex < l_totalRows))) {
                    break
                }
            l_x = l_x0
            {
                var l_columnIndex int64 = l_firstColumn
            _ = l_columnIndex
                var jfirst_N70586 bool = true
_ = jfirst_N70586
                for {
                    if (!jfirst_N70586) {
                        l_columnIndex = ji(l_columnIndex + 1)
                        l_x = ji(l_x + l_tileWidth)
                    }
                    jfirst_N70586 = false
                    if (!jt(jb(l_columnIndex < l_totalColumns))) {
                        break
                    }
                l_tile = jm_getCell_2__hII(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_columnIndex, l_rowIndex)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_tile < 0)) {
                    l_tile = jm_getAnimatedTile_1__hI(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_tile)
                    if (jexc != 0) {
    break
    }
                }
                if jt(jb(l_tile == 0)) {
                    continue
                }
                l_tile = ji(l_tile - 1)
                jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
                if (jexc != 0) {
    break
    }
                jm_drawString_4__hSIII(l_graphics, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(l_stringMaker, l_columnIndex), jgetf_COMMA(l_commonSeps)), l_rowIndex), jgetf_COLON(l_commonSeps)), l_tile)), ji(l_x + 5), ji(l_y + 10), 0)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_setFont_1__hO__xFont(l_graphics, l_font)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_moveDXY_2__pII(this int64, p_dx int64, p_dy int64) int64 {
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
        jm_move_2__hII(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_dx, l_dy)
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__m_moveDXY_2__hII(this, ji(0 - l_dx), ji(0 - l_dy))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_setPosition_3__pIII(this int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        jm_setPosition_2__hII(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_x, l_y)
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__m_setPosition_3__hIII(this, ji(0 - l_x), ji(0 - l_y), l_z)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getTiledLayer_0(this int64) int64 {
        return AllBinaryJ2METiledLayer__uget_tiledLayerP(this)
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getCellWidth_0(this int64) int64 {
        return jm_getCellWidth_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getCellHeight_0(this int64) int64 {
        return jm_getCellHeight_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getCell_2__pII(this int64, p_col int64, p_row int64) int64 {
    var l_col int64 = p_col
    _ = l_col
    var l_row int64 = p_row
    _ = l_row
        return jm_getCell_2__hII(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_col, l_row)
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getColumns_0(this int64) int64 {
        return jm_getColumns_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getRows_0(this int64) int64 {
        return jm_getRows_0(AllBinaryJ2METiledLayer__uget_tiledLayerP(this))
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_setCell_3__pIII(this int64, p_col int64, p_row int64, p_index int64) int64 {
    var l_col int64 = p_col
    _ = l_col
    var l_row int64 = p_row
    _ = l_row
    var l_index int64 = p_index
    _ = l_index
        jm_setCell_3__hIII(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_col, l_row, l_index)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryJ2METiledLayer__m_getAnimatedTile_1__pI(this int64, p_animationTileIndex int64) int64 {
    var l_animationTileIndex int64 = p_animationTileIndex
    _ = l_animationTileIndex
        return jm_getAnimatedTile_1__hI(AllBinaryJ2METiledLayer__uget_tiledLayerP(this), l_animationTileIndex)
    return 0
    return 0
}

