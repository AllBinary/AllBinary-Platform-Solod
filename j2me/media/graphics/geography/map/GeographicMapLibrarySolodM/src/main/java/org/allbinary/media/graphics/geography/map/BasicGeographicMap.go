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

// jclass BasicGeographicMap extends SimpleGeographicMap implements GeographicMapInterface
// jfield BasicGeographicMap mathUtil geographicMapCellPositionFactory geographicMapCellPositionFactoryInterface geographicMapCellTypeFactory
var BasicGeographicMap__sinit int64 = 0
var BasicGeographicMap__sv_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY int64 = 0
func BasicGeographicMap__sget_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY() int64 {
    BasicGeographicMap__clinit()
    return BasicGeographicMap__sv_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY
    return 0
}
func BasicGeographicMap__sset_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY(v int64) int64 {
    BasicGeographicMap__clinit()
    BasicGeographicMap__sv_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY = v
    return v
    return 0
}
func BasicGeographicMap__clinit() int64 {
    if (BasicGeographicMap__sinit != 0) {
        return 0
    }
    BasicGeographicMap__sinit = 1
    SimpleGeographicMap__clinit()
    BasicGeographicMap__sv_NULL_BASIC_GEOGRAPHIC_MAP_ARRAY = jr_newArray(0)
    return 0
    return 0
}
func BasicGeographicMap__initFields(this int64) int64 {
    BasicGeographicMap__uset_mathUtil(this, MathUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGeographicMap__init_9(this int64, p_id int64, p_name int64, p_cellTypeIdToGeographicMapCellType int64, p_tiledLayer int64, p_foregroundBasicColor int64, p_backgroundBasicColor int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64) int64 {
    var l_id int64 = p_id
    _ = l_id
    var l_name int64 = p_name
    _ = l_name
    var l_cellTypeIdToGeographicMapCellType int64 = p_cellTypeIdToGeographicMapCellType
    _ = l_cellTypeIdToGeographicMapCellType
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_geographicMapCellPositionFactoryInterface int64 = p_geographicMapCellPositionFactoryInterface
    _ = l_geographicMapCellPositionFactoryInterface
    var l_geographicMapCellPositionBaseFactory int64 = p_geographicMapCellPositionBaseFactory
    _ = l_geographicMapCellPositionBaseFactory
    var l_geographicMapCellTypeFactory int64 = p_geographicMapCellTypeFactory
    _ = l_geographicMapCellTypeFactory
        SimpleGeographicMap__init_6(this, l_id, l_name, l_cellTypeIdToGeographicMapCellType, l_tiledLayer, l_foregroundBasicColor, l_backgroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMap__initFields(this)
        BasicGeographicMap__uset_geographicMapCellPositionFactoryInterface(this, l_geographicMapCellPositionFactoryInterface)
        BasicGeographicMap__uset_geographicMapCellPositionFactory(this, jm_getInstance_1__hO(l_geographicMapCellPositionBaseFactory, this))
        if (jexc != 0) {
    return 0
    }
        BasicGeographicMap__uset_geographicMapCellTypeFactory(this, l_geographicMapCellTypeFactory)
    return 0
    return 0
}
func BasicGeographicMap__new_9(p_id int64, p_name int64, p_cellTypeIdToGeographicMapCellType int64, p_tiledLayer int64, p_foregroundBasicColor int64, p_backgroundBasicColor int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64) int64 {
    BasicGeographicMap__clinit()
    var this int64 = jnew(jcid_BasicGeographicMap, jsize_BasicGeographicMap)
    _ = this
    BasicGeographicMap__init_9(this, p_id, p_name, p_cellTypeIdToGeographicMapCellType, p_tiledLayer, p_foregroundBasicColor, p_backgroundBasicColor, p_geographicMapCellPositionFactoryInterface, p_geographicMapCellPositionBaseFactory, p_geographicMapCellTypeFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGeographicMap__m_getCellPosition_2__pIO(this int64, p_direction int64, p_oldGeographicMapCellPosition int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
    var l_oldGeographicMapCellPosition int64 = p_oldGeographicMapCellPosition
    _ = l_oldGeographicMapCellPosition
        var jcont_N69613 bool = false
_ = jcont_N69613
        for {
            var jswitch_N69613 int64 = l_direction
_ = jswitch_N69613
            if (jswitch_N69613 == 0) {
                return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), ji(jm_getColumn_0(l_oldGeographicMapCellPosition) - 1), jm_getRow_0(l_oldGeographicMapCellPosition))
            } else if (jswitch_N69613 == 1) {
                return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), ji(jm_getColumn_0(l_oldGeographicMapCellPosition) + 1), jm_getRow_0(l_oldGeographicMapCellPosition))
            } else if (jswitch_N69613 == 2) {
                return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), jm_getColumn_0(l_oldGeographicMapCellPosition), ji(jm_getRow_0(l_oldGeographicMapCellPosition) - 1))
            } else if (jswitch_N69613 == 3) {
                return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), jm_getColumn_0(l_oldGeographicMapCellPosition), ji(jm_getRow_0(l_oldGeographicMapCellPosition) + 1))
            } else {
                jthrow(Exception__new_1(jr_literal(&jls_85dcecf8f8d1, "Only Four Directions")))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMap__m_getCellPositionNoThrow_2__pIO(this int64, p_direction int64, p_oldGeographicMapCellPosition int64) int64 {
    var l_direction int64 = p_direction
    _ = l_direction
    var l_oldGeographicMapCellPosition int64 = p_oldGeographicMapCellPosition
    _ = l_oldGeographicMapCellPosition
        var jcont_N70084 bool = false
_ = jcont_N70084
        for {
            var jswitch_N70084 int64 = l_direction
_ = jswitch_N70084
            if (jswitch_N70084 == 0) {
                if jt(jb(ji(jm_getColumn_0(l_oldGeographicMapCellPosition) - 1) >= 0)) {
                    return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), ji(jm_getColumn_0(l_oldGeographicMapCellPosition) - 1), jm_getRow_0(l_oldGeographicMapCellPosition))
                } else {
                    return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
                }
            } else if (jswitch_N70084 == 1) {
                if jt(jb(ji(jm_getColumn_0(l_oldGeographicMapCellPosition) + 1) < jm_getColumns_0(jm_getAllBinaryTiledLayer_0(this)))) {
                    return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), ji(jm_getColumn_0(l_oldGeographicMapCellPosition) + 1), jm_getRow_0(l_oldGeographicMapCellPosition))
                } else {
                    return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
                }
            } else if (jswitch_N70084 == 2) {
                if jt(jb(ji(jm_getRow_0(l_oldGeographicMapCellPosition) - 1) >= 0)) {
                    return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), jm_getColumn_0(l_oldGeographicMapCellPosition), ji(jm_getRow_0(l_oldGeographicMapCellPosition) - 1))
                } else {
                    return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
                }
            } else if (jswitch_N70084 == 3) {
                if jt(jb(ji(jm_getRow_0(l_oldGeographicMapCellPosition) + 1) < jm_getRows_0(jm_getAllBinaryTiledLayer_0(this)))) {
                    return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), jm_getColumn_0(l_oldGeographicMapCellPosition), ji(jm_getRow_0(l_oldGeographicMapCellPosition) + 1))
                } else {
                    return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
                }
            } else {
                return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
            }
            break
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMap__m_isOfFourDirections_2__pOO(this int64, p_oldGeographicMapCellPosition int64, p_newGeographicMapCellPosition int64) int64 {
    var l_oldGeographicMapCellPosition int64 = p_oldGeographicMapCellPosition
    _ = l_oldGeographicMapCellPosition
    var l_newGeographicMapCellPosition int64 = p_newGeographicMapCellPosition
    _ = l_newGeographicMapCellPosition
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70866 bool = true
_ = jfirst_N70866
            for {
                if (!jfirst_N70866) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70866 = false
                if (!jt(jb(l_index < 4))) {
                    break
                }
            if jt(jb(l_newGeographicMapCellPosition == jm_getCellPositionNoThrow_2__hIO__xint_GeographicMapCellPosition(this, l_index, l_oldGeographicMapCellPosition))) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func BasicGeographicMap__m_getCellPositionAtXY_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(this)
        _ = l_allBinaryTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_i_column int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_x, jm_getCellHeight_0(l_allBinaryTiledLayer)))
        _ = l_i_column
        if (jexc != 0) {
    return 0
    }
        var l_i_row int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_y, jm_getCellWidth_0(l_allBinaryTiledLayer)))
        _ = l_i_row
        if (jexc != 0) {
    return 0
    }
        return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), l_i_column, l_i_row)
    return 0
    return 0
}
func BasicGeographicMap__m_getCellPositionAtXYNoThrow_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(this)
        _ = l_allBinaryTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_i_column int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_x, jm_getCellHeight_0(l_allBinaryTiledLayer)))
        _ = l_i_column
        if (jexc != 0) {
    return 0
    }
        var l_i_row int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_y, jm_getCellWidth_0(l_allBinaryTiledLayer)))
        _ = l_i_row
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jm_getColumns_0(l_allBinaryTiledLayer) > l_i_column)) && jt(jb(jm_getRows_0(l_allBinaryTiledLayer) > l_i_row)))) {
            for {
                return jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), l_i_column, l_i_row)
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
            }
            if (jexc != 0) {
    return 0
    }
        } else {
            return SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
        }
    return 0
    return 0
}
func BasicGeographicMap__m_isOnMap_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(this)
        _ = l_allBinaryTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_i_column int64 = jm_getColumn_0(l_geographicMapCellPosition)
        _ = l_i_column
        if (jexc != 0) {
    return 0
    }
        var l_i_row int64 = jm_getRow_0(l_geographicMapCellPosition)
        _ = l_i_row
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jm_getColumns_0(l_allBinaryTiledLayer) > l_i_column)) && jt(jb(jm_getRows_0(l_allBinaryTiledLayer) > l_i_row)))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func BasicGeographicMap__m_getCellPositionAtNoThrow_5__pIIIIO(this int64, p_x int64, p_y int64, p_x2 int64, p_y2 int64, p_geographicMapCellPositionList int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_x2 int64 = p_x2
    _ = l_x2
    var l_y2 int64 = p_y2
    _ = l_y2
    var l_geographicMapCellPositionList int64 = p_geographicMapCellPositionList
    _ = l_geographicMapCellPositionList
        jm_clear_0(l_geographicMapCellPositionList)
        if (jexc != 0) {
    return 0
    }
        var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(this)
        _ = l_allBinaryTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_i_columnMin int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_x, jm_getCellHeight_0(l_allBinaryTiledLayer)))
        _ = l_i_columnMin
        if (jexc != 0) {
    return 0
    }
        var l_i_rowMin int64 = jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_y, jm_getCellWidth_0(l_allBinaryTiledLayer)))
        _ = l_i_rowMin
        if (jexc != 0) {
    return 0
    }
        var l_i_columnMax int64 = ji(jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_x2, jm_getCellHeight_0(l_allBinaryTiledLayer))) + 1)
        _ = l_i_columnMax
        if (jexc != 0) {
    return 0
    }
        var l_i_rowMax int64 = ji(jm_abs_1__hI(BasicGeographicMap__uget_mathUtil(this), jidiv(l_y2, jm_getCellWidth_0(l_allBinaryTiledLayer))) + 1)
        _ = l_i_rowMax
        if (jexc != 0) {
    return 0
    }
        {
            var l_columnIndex int64 = l_i_columnMin
        _ = l_columnIndex
            var jfirst_N72639 bool = true
_ = jfirst_N72639
            for {
                if (!jfirst_N72639) {
                    l_columnIndex = ji(l_columnIndex + 1)
                }
                jfirst_N72639 = false
                if (!jt(jb(l_columnIndex < l_i_columnMax))) {
                    break
                }
            {
                var l_rowIndex int64 = l_i_rowMin
            _ = l_rowIndex
                var jfirst_N72647 bool = true
_ = jfirst_N72647
                for {
                    if (!jfirst_N72647) {
                        l_rowIndex = ji(l_rowIndex + 1)
                    }
                    jfirst_N72647 = false
                    if (!jt(jb(l_rowIndex < l_i_rowMax))) {
                        break
                    }
                if jt(jb(jt(jb(jm_getColumns_0(l_allBinaryTiledLayer) > l_columnIndex)) && jt(jb(jm_getRows_0(l_allBinaryTiledLayer) > l_rowIndex)))) {
                    jm_add_1__hU(l_geographicMapCellPositionList, jm_getAt_2__hII(BasicGeographicMap__uget_geographicMapCellPositionFactory(this), l_columnIndex, l_rowIndex))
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
        return l_geographicMapCellPositionList
    return 0
    return 0
}
func BasicGeographicMap__m_getCellPositionsAt_3__pOAA(this int64, p_layer int64, p_currentCellPositionArray int64, p_cellPositionArray int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_currentCellPositionArray int64 = p_currentCellPositionArray
    _ = l_currentCellPositionArray
    var l_cellPositionArray int64 = p_cellPositionArray
    _ = l_cellPositionArray
        var l_hasChanged int64 = 0
        _ = l_hasChanged
        var l_size int64 = jr_alen(l_cellPositionArray)
        _ = l_size
        var l_size2 int64 = jr_alen(jr_aget(l_cellPositionArray, 0))
        _ = l_size2
        if (jexc != 0) {
    return 0
    }
        var l_xPortion int64 = jidiv(jm_getXP_0(l_layer), (ji(l_size - 1)))
        _ = l_xPortion
        if (jexc != 0) {
    return 0
    }
        var l_yPortion int64 = jidiv(jm_getYP_0(l_layer), (ji(l_size - 1)))
        _ = l_yPortion
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73361 bool = true
_ = jfirst_N73361
            for {
                if (!jfirst_N73361) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73361 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            {
                var l_index2 int64 = 0
            _ = l_index2
                var jfirst_N73369 bool = true
_ = jfirst_N73369
                for {
                    if (!jfirst_N73369) {
                        l_index2 = ji(l_index2 + 1)
                    }
                    jfirst_N73369 = false
                    if (!jt(jb(l_index2 < l_size2))) {
                        break
                    }
                var l_x int64 = ji(l_xPortion * l_index)
                _ = l_x
                var l_y int64 = ji(l_yPortion * l_index)
                _ = l_y
                jr_aset(jr_aget(l_cellPositionArray, l_index), l_index2, jm_getCellPositionAtXY_2__hII(this, l_x, l_y))
                if (jexc != 0) {
    break
    }
                if jt(jb(jr_aget(jr_aget(l_currentCellPositionArray, l_index), l_index2) != jr_aget(jr_aget(l_cellPositionArray, l_index), l_index2))) {
                    l_hasChanged = 1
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
        return l_hasChanged
    return 0
    return 0
}
func BasicGeographicMap__m_getCellTypeAtXY_2__pII(this int64, p_x int64, p_y int64) int64 {
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_cellPosition int64 = jm_getCellPositionAtXY_2__hII(this, l_x, l_y)
        _ = l_cellPosition
        if (jexc != 0) {
    return 0
    }
        return jm_getCellTypeAt_1__hO__xGeographicMapCellPosition(this, l_cellPosition)
    return 0
    return 0
}
func BasicGeographicMap__m_getGeographicMapCellPositionFactory_0(this int64) int64 {
        return BasicGeographicMap__uget_geographicMapCellPositionFactory(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getGeographicMapCellPositionFactoryInterface_0(this int64) int64 {
        return BasicGeographicMap__uget_geographicMapCellPositionFactoryInterface(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getGeographicMapCellTypeFactory_0(this int64) int64 {
        return BasicGeographicMap__uget_geographicMapCellTypeFactory(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getId_0(this int64) int64 {
        return SimpleGeographicMap__m_getId_0(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getName_0(this int64) int64 {
        return SimpleGeographicMap__m_getName_0(this)
    return 0
    return 0
}
func BasicGeographicMap__m_reset_0(this int64) int64 {
        SimpleGeographicMap__m_reset_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicGeographicMap__m_getAllBinaryTiledLayer_0(this int64) int64 {
        return SimpleGeographicMap__m_getAllBinaryTiledLayer_0(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getCellTypeFromMapCellTypeInt_1__pI(this int64, p_cellTypeId int64) int64 {
    var l_cellTypeId int64 = p_cellTypeId
    _ = l_cellTypeId
        return SimpleGeographicMap__m_getCellTypeFromMapCellTypeInt_1__hI(this, l_cellTypeId)
    return 0
    return 0
}
func BasicGeographicMap__m_getCellTypeAt_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        return SimpleGeographicMap__m_getCellTypeAt_1__hO__xGeographicMapCellPosition(this, l_cellPosition)
    return 0
    return 0
}
func BasicGeographicMap__m_getForegroundBasicColor_0(this int64) int64 {
        return SimpleGeographicMap__m_getForegroundBasicColor_0(this)
    return 0
    return 0
}
func BasicGeographicMap__m_getBackgroundBasicColor_0(this int64) int64 {
        return SimpleGeographicMap__m_getBackgroundBasicColor_0(this)
    return 0
    return 0
}
var jls_85dcecf8f8d1 int64 = 0

