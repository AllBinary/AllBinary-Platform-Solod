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
// jpackage org.allbinary.game.layer.geographic.map

// jclass LayerCoveringCellPositionsUtil extends Object
// jfield LayerCoveringCellPositionsUtil cellPositionsUtil
var LayerCoveringCellPositionsUtil__sinit int64 = 0
var LayerCoveringCellPositionsUtil__sv_instance int64 = 0
func LayerCoveringCellPositionsUtil__sget_instance() int64 {
    LayerCoveringCellPositionsUtil__clinit()
    return LayerCoveringCellPositionsUtil__sv_instance
    return 0
}
func LayerCoveringCellPositionsUtil__sset_instance(v int64) int64 {
    LayerCoveringCellPositionsUtil__clinit()
    LayerCoveringCellPositionsUtil__sv_instance = v
    return v
    return 0
}
func LayerCoveringCellPositionsUtil__clinit() int64 {
    if (LayerCoveringCellPositionsUtil__sinit != 0) {
        return 0
    }
    LayerCoveringCellPositionsUtil__sinit = 1
    Object__clinit()
    LayerCoveringCellPositionsUtil__sv_instance = LayerCoveringCellPositionsUtil__new_0()
    return 0
    return 0
}
func LayerCoveringCellPositionsUtil__initFields(this int64) int64 {
    LayerCoveringCellPositionsUtil__uset_cellPositionsUtil(this, CellPositionsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerCoveringCellPositionsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LayerCoveringCellPositionsUtil__initFields(this)
    return 0
}
func LayerCoveringCellPositionsUtil__new_0() int64 {
    LayerCoveringCellPositionsUtil__clinit()
    var this int64 = jnew(jcid_LayerCoveringCellPositionsUtil, jsize_LayerCoveringCellPositionsUtil)
    _ = this
    LayerCoveringCellPositionsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerCoveringCellPositionsUtil__s_getInstance_0() int64 {
    LayerCoveringCellPositionsUtil__clinit()
        return LayerCoveringCellPositionsUtil__sget_instance()
    return 0
    return 0
}
func LayerCoveringCellPositionsUtil__m_getAllXY_5__pOOIIO(this int64, p_geographicMapInterface int64, p_layerInterface int64, p_x int64, p_y int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        var l_topLeftGeographicMapCellPosition int64 = jm_getCellPositionAtXY_2__hII(l_geographicMapInterface, l_x, l_y)
        _ = l_topLeftGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        return jm_getAll_4__hOOOO__xBasicGeographicMap_GeographicMapCellPosition_AllBinaryLayer_BasicArrayList(this, l_geographicMapInterface, l_topLeftGeographicMapCellPosition, l_layerInterface, l_reusableList)
    return 0
    return 0
}
func LayerCoveringCellPositionsUtil__m_getAll_4__pOOOO(this int64, p_geographicMapInterface int64, p_topLeftGeographicMapCellPosition int64, p_layerInterface int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_topLeftGeographicMapCellPosition int64 = p_topLeftGeographicMapCellPosition
    _ = l_topLeftGeographicMapCellPosition
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        jm_clear_0(l_reusableList)
        if (jexc != 0) {
    return 0
    }
        var l_columns int64 = jidiv(jm_getWidth_0(l_layerInterface), jm_getCellWidth_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)))
        _ = l_columns
        if (jexc != 0) {
    return 0
    }
        var l_rows int64 = jidiv(jm_getHeight_0(l_layerInterface), jm_getCellHeight_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)))
        _ = l_rows
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_columns == 0)) {
            l_columns = 1
        }
        if jt(jb(l_rows == 0)) {
            l_rows = 1
        }
        return jm_getAll_5__hOOIIO__xBasicGeographicMap_GeographicMapCellPosition_int_int_BasicArrayList(LayerCoveringCellPositionsUtil__uget_cellPositionsUtil(this), l_geographicMapInterface, l_topLeftGeographicMapCellPosition, l_columns, l_rows, l_reusableList)
    return 0
    return 0
}

