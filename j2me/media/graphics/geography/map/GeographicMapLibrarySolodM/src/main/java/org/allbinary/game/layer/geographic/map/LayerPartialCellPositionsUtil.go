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

// jclass LayerPartialCellPositionsUtil extends Object
var LayerPartialCellPositionsUtil__sinit int64 = 0
var LayerPartialCellPositionsUtil__sv_instance int64 = 0
func LayerPartialCellPositionsUtil__sget_instance() int64 {
    LayerPartialCellPositionsUtil__clinit()
    return LayerPartialCellPositionsUtil__sv_instance
    return 0
}
func LayerPartialCellPositionsUtil__sset_instance(v int64) int64 {
    LayerPartialCellPositionsUtil__clinit()
    LayerPartialCellPositionsUtil__sv_instance = v
    return v
    return 0
}
func LayerPartialCellPositionsUtil__clinit() int64 {
    if (LayerPartialCellPositionsUtil__sinit != 0) {
        return 0
    }
    LayerPartialCellPositionsUtil__sinit = 1
    Object__clinit()
    LayerPartialCellPositionsUtil__sv_instance = LayerPartialCellPositionsUtil__new_0()
    return 0
    return 0
}
func LayerPartialCellPositionsUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func LayerPartialCellPositionsUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LayerPartialCellPositionsUtil__initFields(this)
    return 0
}
func LayerPartialCellPositionsUtil__new_0() int64 {
    LayerPartialCellPositionsUtil__clinit()
    var this int64 = jnew(jcid_LayerPartialCellPositionsUtil, jsize_LayerPartialCellPositionsUtil)
    _ = this
    LayerPartialCellPositionsUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerPartialCellPositionsUtil__m_getAll_3__pOOO(this int64, p_geographicMapInterface int64, p_layerInterface int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        jm_clear_0(l_reusableList)
        if (jexc != 0) {
    return 0
    }
        var l_topLeftGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, jm_getXP_0(l_layerInterface), jm_getYP_0(l_layerInterface))
        _ = l_topLeftGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_topRightGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(jm_getXP_0(l_layerInterface) + jm_getWidth_0(l_layerInterface)), jm_getYP_0(l_layerInterface))
        _ = l_topRightGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_bottomLeftGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, jm_getXP_0(l_layerInterface), ji(jm_getYP_0(l_layerInterface) + jm_getHeight_0(l_layerInterface)))
        _ = l_bottomLeftGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_bottomRightGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(jm_getXP_0(l_layerInterface) + jm_getWidth_0(l_layerInterface)), ji(jm_getYP_0(l_layerInterface) + jm_getHeight_0(l_layerInterface)))
        _ = l_bottomRightGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_topLeftGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_topLeftGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_topRightGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jb(l_topLeftGeographicMapCellPosition != l_topRightGeographicMapCellPosition)))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_topRightGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_bottomLeftGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomLeftGeographicMapCellPosition))))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomLeftGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_bottomRightGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomRightGeographicMapCellPosition))))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomRightGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        return l_reusableList
    return 0
    return 0
}
func LayerPartialCellPositionsUtil__m_getAllDXY_5__pOOIIO(this int64, p_geographicMapInterface int64, p_layerInterface int64, p_dx int64, p_dy int64, p_reusableList int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_reusableList int64 = p_reusableList
    _ = l_reusableList
        jm_clear_0(l_reusableList)
        if (jexc != 0) {
    return 0
    }
        var l_topLeftGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(jm_getXP_0(l_layerInterface) + l_dx), ji(jm_getYP_0(l_layerInterface) + l_dy))
        _ = l_topLeftGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_topRightGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(ji(jm_getXP_0(l_layerInterface) + jm_getWidth_0(l_layerInterface)) + l_dx), ji(jm_getYP_0(l_layerInterface) + l_dy))
        _ = l_topRightGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_bottomLeftGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(jm_getXP_0(l_layerInterface) + l_dx), ji(ji(jm_getYP_0(l_layerInterface) + jm_getHeight_0(l_layerInterface)) + l_dy))
        _ = l_bottomLeftGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        var l_bottomRightGeographicMapCellPosition int64 = jm_getCellPositionAtXYNoThrow_2__hII(l_geographicMapInterface, ji(ji(jm_getXP_0(l_layerInterface) + jm_getWidth_0(l_layerInterface)) + l_dx), ji(ji(jm_getYP_0(l_layerInterface) + jm_getHeight_0(l_layerInterface)) + l_dy))
        _ = l_bottomRightGeographicMapCellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_topLeftGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_topLeftGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_topRightGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jb(l_topLeftGeographicMapCellPosition != l_topRightGeographicMapCellPosition)))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_topRightGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_bottomLeftGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomLeftGeographicMapCellPosition))))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomLeftGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jb(l_bottomRightGeographicMapCellPosition != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) && jt(jnot(jm_contains_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomRightGeographicMapCellPosition))))) {
            jm_add_1__hO__xGeographicMapCellPosition(l_reusableList, l_bottomRightGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
        }
        return l_reusableList
    return 0
    return 0
}
func LayerPartialCellPositionsUtil__s_getInstance_0() int64 {
    LayerPartialCellPositionsUtil__clinit()
        return LayerPartialCellPositionsUtil__sget_instance()
    return 0
    return 0
}

