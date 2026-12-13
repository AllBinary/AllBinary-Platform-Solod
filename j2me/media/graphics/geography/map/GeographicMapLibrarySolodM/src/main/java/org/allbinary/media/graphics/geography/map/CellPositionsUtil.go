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
// jpackage org.allbinary.media.graphics.geography.map

// jclass CellPositionsUtil extends Object
// jfield CellPositionsUtil reusableSingleThreadedSurroundingList surroundArray
var CellPositionsUtil__sinit int64 = 0
var CellPositionsUtil__sv_instance int64 = 0
func CellPositionsUtil__sget_instance() int64 {
    CellPositionsUtil__clinit()
    return CellPositionsUtil__sv_instance
    return 0
}
func CellPositionsUtil__sset_instance(v int64) int64 {
    CellPositionsUtil__clinit()
    CellPositionsUtil__sv_instance = v
    return v
    return 0
}
func CellPositionsUtil__clinit() int64 {
    if (CellPositionsUtil__sinit != 0) {
        return 0
    }
    CellPositionsUtil__sinit = 1
    Object__clinit()
    CellPositionsUtil__sv_instance = CellPositionsUtil__new_0()
    return 0
    return 0
}
func CellPositionsUtil__initFields(this int64) int64 {
    CellPositionsUtil__uset_reusableSingleThreadedSurroundingList(this, BasicArrayListS__new_1(8))
    if (jexc != 0) {
        return 0
    }
    CellPositionsUtil__uset_surroundArray(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(8), 0, jr_aput(jr_aput(jr_newArray(2), 0, (-1)), 1, (-1))), 1, jr_aput(jr_aput(jr_newArray(2), 0, 0), 1, (-1))), 2, jr_aput(jr_aput(jr_newArray(2), 0, 1), 1, (-1))), 3, jr_aput(jr_aput(jr_newArray(2), 0, (-1)), 1, 1)), 4, jr_aput(jr_aput(jr_newArray(2), 0, 0), 1, 1)), 5, jr_aput(jr_aput(jr_newArray(2), 0, 1), 1, 1)), 6, jr_aput(jr_aput(jr_newArray(2), 0, 1), 1, 0)), 7, jr_aput(jr_aput(jr_newArray(2), 0, (-1)), 1, 0)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CellPositionsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CellPositionsUtil__initFields(this)
    return 0
}
func CellPositionsUtil__new_0() int64 {
    CellPositionsUtil__clinit()
    var this int64 = jnew(jcid_CellPositionsUtil, jsize_CellPositionsUtil)
    _ = this
    CellPositionsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CellPositionsUtil__s_getInstance_0() int64 {
    CellPositionsUtil__clinit()
        return CellPositionsUtil__sget_instance()
    return 0
    return 0
}
func CellPositionsUtil__m_getAll_5__pOOIIO(this int64, p_geographicMapInterface int64, p_topRightGeographicMapCellPosition int64, p_columns int64, p_rows int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_topRightGeographicMapCellPosition int64 = p_topRightGeographicMapCellPosition
    _ = l_topRightGeographicMapCellPosition
    var l_columns int64 = p_columns
    _ = l_columns
    var l_rows int64 = p_rows
    _ = l_rows
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        jm_clear_0(l_reusableList)
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface)
        _ = l_geographicMapCellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_lastColumn int64 = ji(jm_getColumn_0(l_topRightGeographicMapCellPosition) + l_columns)
        _ = l_lastColumn
        if (jexc != 0) {
    return 0
    }
        var l_lastRow int64 = ji(jm_getRow_0(l_topRightGeographicMapCellPosition) + l_rows)
        _ = l_lastRow
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt((jb(jt(jb(l_columns > 1)) && jt(jb(l_lastColumn > jm_getColumns_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface))))))) || jt((jb(jt(jb(l_rows > 1)) && jt(jb(l_lastRow > jm_getRows_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface))))))))) {
            return l_reusableList
        }
        {
            var l_rowIndex int64 = 0
        _ = l_rowIndex
            var jfirst_N69417 bool = true
_ = jfirst_N69417
            for {
                if (!jfirst_N69417) {
                    l_rowIndex = ji(l_rowIndex + 1)
                }
                jfirst_N69417 = false
                if (!jt(jb(l_rowIndex < l_rows))) {
                    break
                }
            {
                var l_columnIndex int64 = 0
            _ = l_columnIndex
                var jfirst_N69425 bool = true
_ = jfirst_N69425
                for {
                    if (!jfirst_N69425) {
                        l_columnIndex = ji(l_columnIndex + 1)
                    }
                    jfirst_N69425 = false
                    if (!jt(jb(l_columnIndex < l_columns))) {
                        break
                    }
                var l_geographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, ji(jm_getColumn_0(l_topRightGeographicMapCellPosition) + l_columnIndex), ji(jm_getRow_0(l_topRightGeographicMapCellPosition) + l_rowIndex))
                _ = l_geographicMapCellPosition
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_geographicMapCellPosition)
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
        return l_reusableList
    return 0
    return 0
}
func CellPositionsUtil__m_getAllSurrounding_3__pOOO(this int64, p_geographicMapInterface int64, p_occupyList int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_occupyList int64 = p_occupyList
    _ = l_occupyList
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        jm_clear_0(l_reusableList)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(l_occupyList) - 1)
        _ = l_index
            var jfirst_N69957 bool = true
_ = jfirst_N69957
            for {
                if (!jfirst_N69957) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69957 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_layerGeographicMapCellPosition int64 = jm_get_1__hI(l_occupyList, l_index)
            _ = l_layerGeographicMapCellPosition
            if (jexc != 0) {
    break
    }
            var l_surroundingGeographicMapCellPositionList int64 = jm_getAllSurroundingAt_3__hOOO(this, l_geographicMapInterface, l_layerGeographicMapCellPosition, CellPositionsUtil__uget_reusableSingleThreadedSurroundingList(this))
            _ = l_surroundingGeographicMapCellPositionList
            if (jexc != 0) {
    break
    }
            {
                var l_index2 int64 = ji(jm_size_0(l_surroundingGeographicMapCellPositionList) - 1)
            _ = l_index2
                var jfirst_N70113 bool = true
_ = jfirst_N70113
                for {
                    if (!jfirst_N70113) {
                        l_index2 = ji(l_index2 - 1)
                    }
                    jfirst_N70113 = false
                    if (!jt(jb(l_index2 >= 0))) {
                        break
                    }
                var l_geographicMapCellPosition int64 = jm_get_1__hI(l_surroundingGeographicMapCellPositionList, l_index2)
                _ = l_geographicMapCellPosition
                if (jexc != 0) {
    break
    }
                if jt(jb(jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_reusableList, l_geographicMapCellPosition))) && jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_occupyList, l_geographicMapCellPosition))))) {
                    jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_geographicMapCellPosition)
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
        return l_reusableList
    return 0
    return 0
}
func CellPositionsUtil__m_getAllSurroundingAt_3__pOOO(this int64, p_geographicMapInterface int64, p_layerGeographicMapCellPosition int64, p_reusableSurroundingList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_layerGeographicMapCellPosition int64 = p_layerGeographicMapCellPosition
    _ = l_layerGeographicMapCellPosition
    var l_reusableSurroundingList int64 = p_reusableSurroundingList
    _ = l_reusableSurroundingList
        jm_clear_0(l_reusableSurroundingList)
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface)
        _ = l_geographicMapCellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_tiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
        _ = l_tiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_row int64 = 0
        _ = l_row
        var l_column int64 = 0
        _ = l_column
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70967 bool = true
_ = jfirst_N70967
            for {
                if (!jfirst_N70967) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70967 = false
                if (!jt(jb(l_index < 8))) {
                    break
                }
            l_column = ji(jm_getColumn_0(l_layerGeographicMapCellPosition) + jr_aget(jr_aget(CellPositionsUtil__uget_surroundArray(this), l_index), 0))
            if (jexc != 0) {
    break
    }
            l_row = ji(jm_getRow_0(l_layerGeographicMapCellPosition) + jr_aget(jr_aget(CellPositionsUtil__uget_surroundArray(this), l_index), 1))
            if (jexc != 0) {
    break
    }
            if jt(jm_isOnTileLayer_2__hII(l_tiledLayer, l_column, l_row)) {
                var l_geographicMapCellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, l_column, l_row)
                _ = l_geographicMapCellPosition
                if (jexc != 0) {
    break
    }
                jm_add_1__hO__xGeographicMapCellPosition(l_reusableSurroundingList, l_geographicMapCellPosition)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_reusableSurroundingList
    return 0
    return 0
}

