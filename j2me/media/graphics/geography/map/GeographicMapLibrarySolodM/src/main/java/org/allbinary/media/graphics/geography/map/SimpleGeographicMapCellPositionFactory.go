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

// jclass SimpleGeographicMapCellPositionFactory extends Object implements GeographicMapCellPositionFactoryInterface
var SimpleGeographicMapCellPositionFactory__sinit int64 = 0
var SimpleGeographicMapCellPositionFactory__sv_NULL_GEOGRAPHIC_MAP_CELL_POSITION int64 = 0
func SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION() int64 {
    SimpleGeographicMapCellPositionFactory__clinit()
    return SimpleGeographicMapCellPositionFactory__sv_NULL_GEOGRAPHIC_MAP_CELL_POSITION
    return 0
}
func SimpleGeographicMapCellPositionFactory__sset_NULL_GEOGRAPHIC_MAP_CELL_POSITION(v int64) int64 {
    SimpleGeographicMapCellPositionFactory__clinit()
    SimpleGeographicMapCellPositionFactory__sv_NULL_GEOGRAPHIC_MAP_CELL_POSITION = v
    return v
    return 0
}
func SimpleGeographicMapCellPositionFactory__clinit() int64 {
    if (SimpleGeographicMapCellPositionFactory__sinit != 0) {
        return 0
    }
    SimpleGeographicMapCellPositionFactory__sinit = 1
    Object__clinit()
    SimpleGeographicMapCellPositionFactory__sv_NULL_GEOGRAPHIC_MAP_CELL_POSITION = GeographicMapCellPosition__new_6((-1), (-1), (-1), (-1), (-1), (-1))
    return 0
    return 0
}
func SimpleGeographicMapCellPositionFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleGeographicMapCellPositionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimpleGeographicMapCellPositionFactory__initFields(this)
    return 0
}
func SimpleGeographicMapCellPositionFactory__new_0() int64 {
    SimpleGeographicMapCellPositionFactory__clinit()
    var this int64 = jnew(jcid_SimpleGeographicMapCellPositionFactory, jsize_SimpleGeographicMapCellPositionFactory)
    _ = this
    SimpleGeographicMapCellPositionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimpleGeographicMapCellPositionFactory__m_getInstance_7__pOIIIIII(this int64, p_geographicMapInterface int64, p_i_column int64, p_i_row int64, p_columns int64, p_rows int64, p_width int64, p_height int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_i_column int64 = p_i_column
    _ = l_i_column
    var l_i_row int64 = p_i_row
    _ = l_i_row
    var l_columns int64 = p_columns
    _ = l_columns
    var l_rows int64 = p_rows
    _ = l_rows
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        return GeographicMapCellPosition__new_6(l_i_column, l_i_row, l_columns, l_rows, l_width, l_height)
    return 0
    return 0
}

