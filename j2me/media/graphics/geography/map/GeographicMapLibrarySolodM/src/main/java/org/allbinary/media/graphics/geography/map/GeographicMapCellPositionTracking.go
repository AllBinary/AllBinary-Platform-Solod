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

// jclass GeographicMapCellPositionTracking extends Object
// jfield GeographicMapCellPositionTracking currentGeographicMapCellPosition previousGeographicMapCellPosition newGeographicMapCellPosition currentCellType
var GeographicMapCellPositionTracking__sinit int64 = 0
func GeographicMapCellPositionTracking__clinit() int64 {
    if (GeographicMapCellPositionTracking__sinit != 0) {
        return 0
    }
    GeographicMapCellPositionTracking__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GeographicMapCellPositionTracking__initFields(this int64) int64 {
    GeographicMapCellPositionTracking__uset_currentGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellPositionTracking__uset_previousGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellPositionTracking__uset_newGeographicMapCellPosition(this, SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellPositionTracking__uset_currentCellType(this, GeographicMapCellType__sget_NULL_GEOGRAPHIC_MAP_CELL_TYPE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellPositionTracking__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellPositionTracking__initFields(this)
    return 0
    return 0
}
func GeographicMapCellPositionTracking__new_0() int64 {
    GeographicMapCellPositionTracking__clinit()
    var this int64 = jnew(jcid_GeographicMapCellPositionTracking, jsize_GeographicMapCellPositionTracking)
    _ = this
    GeographicMapCellPositionTracking__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellPositionTracking__m_getCurrentOverCellType_1__pO(this int64, p_geographicMap int64) int64 {
    var l_geographicMap int64 = p_geographicMap
    _ = l_geographicMap
        var l_geographicMapCellPosition int64 = GeographicMapCellPositionTracking__uget_currentGeographicMapCellPosition(this)
        _ = l_geographicMapCellPosition
        if jt(jb(l_geographicMapCellPosition != GeographicMapCellPositionTracking__uget_previousGeographicMapCellPosition(this))) {
            GeographicMapCellPositionTracking__uset_currentCellType(this, jm_getCellTypeAt_1__hO__xGeographicMapCellPosition(l_geographicMap, l_geographicMapCellPosition))
            if (jexc != 0) {
    return 0
    }
        }
        return GeographicMapCellPositionTracking__uget_currentCellType(this)
    return 0
    return 0
}
func GeographicMapCellPositionTracking__m_updateStart_2__pOO(this int64, p_gameCanvasInterface int64, p_layer int64) int64 {
    var l_gameCanvasInterface int64 = p_gameCanvasInterface
    _ = l_gameCanvasInterface
    var l_layer int64 = p_layer
    _ = l_layer
        if jt(jb(l_gameCanvasInterface != SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION())) {
            var l_geographicMapCompositeInterface int64 = jm_getLayerManager_0(l_gameCanvasInterface)
            _ = l_geographicMapCompositeInterface
            if (jexc != 0) {
    return 0
    }
            var l_geographicMapInterface int64 = jr_aget(jm_getGeographicMapInterface_0(l_geographicMapCompositeInterface), 0)
            _ = l_geographicMapInterface
            if (jexc != 0) {
    return 0
    }
            GeographicMapCellPositionTracking__uset_newGeographicMapCellPosition(this, jm_getCellPositionAtXY_2__hII(l_geographicMapInterface, ji(jm_getXP_0(l_layer) + jm_getHalfWidth_0(l_layer)), ji(jm_getYP_0(l_layer) + jm_getHalfHeight_0(l_layer))))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(GeographicMapCellPositionTracking__uget_newGeographicMapCellPosition(this) != GeographicMapCellPositionTracking__uget_currentGeographicMapCellPosition(this))) {
                GeographicMapCellPositionTracking__uset_currentGeographicMapCellPosition(this, GeographicMapCellPositionTracking__uget_newGeographicMapCellPosition(this))
                return 1
            }
        }
        return 0
    return 0
    return 0
}
func GeographicMapCellPositionTracking__m_updateEnd_0(this int64) int64 {
        if jt(jb(GeographicMapCellPositionTracking__uget_currentGeographicMapCellPosition(this) != GeographicMapCellPositionTracking__uget_previousGeographicMapCellPosition(this))) {
            GeographicMapCellPositionTracking__uset_previousGeographicMapCellPosition(this, GeographicMapCellPositionTracking__uget_currentGeographicMapCellPosition(this))
            return 1
        }
        return 0
    return 0
    return 0
}
func GeographicMapCellPositionTracking__m_getPreviousGeographicMapCellPosition_0(this int64) int64 {
        return GeographicMapCellPositionTracking__uget_previousGeographicMapCellPosition(this)
    return 0
    return 0
}
func GeographicMapCellPositionTracking__m_getCurrentGeographicMapCellPosition_0(this int64) int64 {
        return GeographicMapCellPositionTracking__uget_currentGeographicMapCellPosition(this)
    return 0
    return 0
}

