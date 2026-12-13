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

// jclass AllBinaryTiledLayer extends Layer implements NamedInterface PaintableInterface
// jfield AllBinaryTiledLayer cellWidth cellHeight halfWidth halfHeight halfCellWidth halfCellHeight dataId
var AllBinaryTiledLayer__sinit int64 = 0
func AllBinaryTiledLayer__clinit() int64 {
    if (AllBinaryTiledLayer__sinit != 0) {
        return 0
    }
    AllBinaryTiledLayer__sinit = 1
    Layer__clinit()
    return 0
    return 0
}
func AllBinaryTiledLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryTiledLayer__init_5(this int64, p_dataId int64, p_width int64, p_height int64, p_cellWidth int64, p_cellHeight int64) int64 {
    var l_dataId int64 = p_dataId
    _ = l_dataId
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_cellWidth int64 = p_cellWidth
    _ = l_cellWidth
    var l_cellHeight int64 = p_cellHeight
    _ = l_cellHeight
        Layer__init_2(this, 0, 0)
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__initFields(this)
        AllBinaryTiledLayer__uset_dataId(this, l_dataId)
        jm_setLayerWidth_1__hI(this, l_width)
        if (jexc != 0) {
    return 0
    }
        jm_setLayerHeight_1__hI(this, l_height)
        if (jexc != 0) {
    return 0
    }
        Layer__m_setPosition_3__hIII(this, 0, 0, 0)
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__uset_cellWidth(this, l_cellWidth)
        AllBinaryTiledLayer__uset_cellHeight(this, l_cellHeight)
        AllBinaryTiledLayer__uset_halfWidth(this, (jishr(jm_getWidth_0(this), 1)))
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__uset_halfHeight(this, (jishr(jm_getHeight_0(this), 1)))
        if (jexc != 0) {
    return 0
    }
        AllBinaryTiledLayer__uset_halfCellWidth(this, (jishr(l_cellWidth, 1)))
        AllBinaryTiledLayer__uset_halfCellHeight(this, (jishr(l_cellHeight, 1)))
    return 0
    return 0
}
func AllBinaryTiledLayer__new_5(p_dataId int64, p_width int64, p_height int64, p_cellWidth int64, p_cellHeight int64) int64 {
    AllBinaryTiledLayer__clinit()
    var this int64 = jnew(jcid_AllBinaryTiledLayer, jsize_AllBinaryTiledLayer)
    _ = this
    AllBinaryTiledLayer__init_5(this, p_dataId, p_width, p_height, p_cellWidth, p_cellHeight)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryTiledLayer__m_setCells_1__pA(this int64, p_mapTwoDArray int64) int64 {
    var l_mapTwoDArray int64 = p_mapTwoDArray
    _ = l_mapTwoDArray
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9488c6cbcf78, "Start: r: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jr_alen(l_mapTwoDArray))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b6d99a339f1d, " c: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jr_alen(jr_aget(l_mapTwoDArray, 0)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8213a01fbb1c, " rows: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getRows_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a5141fdc74c6, " columns: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getColumns_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(AllBinaryTiledLayer__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_e62b2a73ee38, "setCells"))
        if (jexc != 0) {
    return 0
    }
        var l_rows int64 = jm_getRows_0(this)
        _ = l_rows
        if (jexc != 0) {
    return 0
    }
        var l_columns int64 = jm_getColumns_0(this)
        _ = l_columns
        if (jexc != 0) {
    return 0
    }
        {
            var l_col int64 = 0
        _ = l_col
            var jfirst_N70274 bool = true
_ = jfirst_N70274
            for {
                if (!jfirst_N70274) {
                    l_col = ji(l_col + 1)
                }
                jfirst_N70274 = false
                if (!jt(jb(l_col < l_columns))) {
                    break
                }
            {
                var l_row int64 = 0
            _ = l_row
                var jfirst_N70282 bool = true
_ = jfirst_N70282
                for {
                    if (!jfirst_N70282) {
                        l_row = ji(l_row + 1)
                    }
                    jfirst_N70282 = false
                    if (!jt(jb(l_row < l_rows))) {
                        break
                    }
                jm_setCell_3__hIIU(this, l_col, l_row, jr_aget(jr_aget(l_mapTwoDArray, l_row), l_col))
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
    return 0
    return 0
}
func AllBinaryTiledLayer__m_updateCells_3__pAII(this int64, p_mapTwoDArray int64, p_fromTileId int64, p_toTileId int64) int64 {
    var l_mapTwoDArray int64 = p_mapTwoDArray
    _ = l_mapTwoDArray
    var l_fromTileId int64 = p_fromTileId
    _ = l_fromTileId
    var l_toTileId int64 = p_toTileId
    _ = l_toTileId
        var l_rows int64 = jm_getRows_0(this)
        _ = l_rows
        if (jexc != 0) {
    return 0
    }
        var l_columns int64 = jm_getColumns_0(this)
        _ = l_columns
        if (jexc != 0) {
    return 0
    }
        {
            var l_col int64 = 0
        _ = l_col
            var jfirst_N70632 bool = true
_ = jfirst_N70632
            for {
                if (!jfirst_N70632) {
                    l_col = ji(l_col + 1)
                }
                jfirst_N70632 = false
                if (!jt(jb(l_col < l_columns))) {
                    break
                }
            {
                var l_row int64 = 0
            _ = l_row
                var jfirst_N70640 bool = true
_ = jfirst_N70640
                for {
                    if (!jfirst_N70640) {
                        l_row = ji(l_row + 1)
                    }
                    jfirst_N70640 = false
                    if (!jt(jb(l_row < l_rows))) {
                        break
                    }
                if jt(jb(l_fromTileId == jr_aget(jr_aget(l_mapTwoDArray, l_row), l_col))) {
                    jr_aset(jr_aget(l_mapTwoDArray, l_row), l_col, l_toTileId)
                    if (jexc != 0) {
    break
    }
                    jm_setCell_3__hIIU(this, l_col, l_row, jr_aget(jr_aget(l_mapTwoDArray, l_row), l_col))
                    if (jexc != 0) {
    break
    }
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
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getName_0(this int64) int64 {
        return jr_classNameOf(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func AllBinaryTiledLayer__m_paintThreed_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getX2_0(this int64) int64 {
        return ji(AllBinaryTiledLayer__uget_x(this) + jm_getWidth_0(this))
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getY2_0(this int64) int64 {
        return ji(AllBinaryTiledLayer__uget_y(this) + jm_getHeight_0(this))
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getZ2_0(this int64) int64 {
        return ji((jladd(AllBinaryTiledLayer__uget_z(this), jm_getDepth_0(this))))
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getCellWidth_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_cellWidth(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getCellHeight_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_cellHeight(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getCell_2__pII(this int64, p_col int64, p_row int64) int64 {
    var l_col int64 = p_col
    _ = l_col
    var l_row int64 = p_row
    _ = l_row
        return (-1)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getColumns_0(this int64) int64 {
        return (-1)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getRows_0(this int64) int64 {
        return (-1)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_setCell_3__pIII(this int64, p_col int64, p_row int64, p_tileIndex int64) int64 {
    var l_col int64 = p_col
    _ = l_col
    var l_row int64 = p_row
    _ = l_row
    var l_tileIndex int64 = p_tileIndex
    _ = l_tileIndex
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getHalfWidth_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_halfWidth(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getHalfHeight_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_halfHeight(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getDataId_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_dataId(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getHalfCellWidth_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_halfCellWidth(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getHalfCellHeight_0(this int64) int64 {
        return AllBinaryTiledLayer__uget_halfCellHeight(this)
    return 0
    return 0
}
func AllBinaryTiledLayer__m_isOnTileLayer_2__pII(this int64, p_column int64, p_row int64) int64 {
    var l_column int64 = p_column
    _ = l_column
    var l_row int64 = p_row
    _ = l_row
        if jt(jb(jt(jb(jt(jb(jt(jb(jm_getColumns_0(this) > l_column)) && jt(jb(jm_getRows_0(this) > l_row)))) && jt(jb(l_row >= 0)))) && jt(jb(l_column >= 0)))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func AllBinaryTiledLayer__m_getAnimatedTile_1__pI(this int64, p_animationTileIndex int64) int64 {
    var l_animationTileIndex int64 = p_animationTileIndex
    _ = l_animationTileIndex
        return l_animationTileIndex
    return 0
    return 0
}
var jls_9488c6cbcf78 int64 = 0
var jls_b6d99a339f1d int64 = 0
var jls_8213a01fbb1c int64 = 0
var jls_a5141fdc74c6 int64 = 0
var jls_e62b2a73ee38 int64 = 0

