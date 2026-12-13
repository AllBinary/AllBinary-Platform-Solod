// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.game.behavior.topview

// jclass NonPlayerTopViewCharacterBehavior extends TopViewCharacterBehavior
// jfield NonPlayerTopViewCharacterBehavior geographicMapBehavior CLIFF
var NonPlayerTopViewCharacterBehavior__sinit int64 = 0
func NonPlayerTopViewCharacterBehavior__clinit() int64 {
    if (NonPlayerTopViewCharacterBehavior__sinit != 0) {
        return 0
    }
    NonPlayerTopViewCharacterBehavior__sinit = 1
    TopViewCharacterBehavior__clinit()
    return 0
    return 0
}
func NonPlayerTopViewCharacterBehavior__initFields(this int64) int64 {
    NonPlayerTopViewCharacterBehavior__uset_geographicMapBehavior(this, MultiGeographicMapBehavior__new_0())
    if (jexc != 0) {
        return 0
    }
    NonPlayerTopViewCharacterBehavior__uset_CLIFF(this, BasicTerrainInfo__new_1(jgetf_DOWN(AngleFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NonPlayerTopViewCharacterBehavior__init_0(this int64) int64 {
    TopViewCharacterBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NonPlayerTopViewCharacterBehavior__initFields(this)
    return 0
}
func NonPlayerTopViewCharacterBehavior__new_0() int64 {
    NonPlayerTopViewCharacterBehavior__clinit()
    var this int64 = jnew(jcid_NonPlayerTopViewCharacterBehavior, jsize_NonPlayerTopViewCharacterBehavior)
    _ = this
    NonPlayerTopViewCharacterBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NonPlayerTopViewCharacterBehavior__m_terrainEvent_7__pOOIIAAO(this int64, p_layer int64, p_direction int64, p_x int64, p_y int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_geographicMapCellPosition int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_direction int64 = p_direction
    _ = l_direction
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_maxColumns int64 = jm_getColumns_0(jm_getAllBinaryTiledLayer_0(jr_aget(l_geographicMapInterfaceArray, 0)))
        _ = l_maxColumns
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jm_getColumn_0(l_geographicMapCellPosition) > 0)) && jt(jb(jm_getColumn_0(l_geographicMapCellPosition) < l_maxColumns)))) {
            var l_nextTerrainGeographicMapCellPosition int64 = SimpleGeographicMapCellPositionFactory__sget_NULL_GEOGRAPHIC_MAP_CELL_POSITION()
            _ = l_nextTerrainGeographicMapCellPosition
            var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(jr_aget(l_geographicMapInterfaceArray, 0))
            _ = l_geographicMapCellPositionFactory
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_direction == jgetf_LEFT(DirectionFactory__s_getInstance_0()))) {
                l_nextTerrainGeographicMapCellPosition = jm_getAt_2__hII(l_geographicMapCellPositionFactory, ji(jm_getColumn_0(l_geographicMapCellPosition) - 1), jm_getRow_0(l_geographicMapCellPosition))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_direction == jgetf_RIGHT(DirectionFactory__s_getInstance_0()))) {
                l_nextTerrainGeographicMapCellPosition = jm_getAt_2__hII(l_geographicMapCellPositionFactory, ji(jm_getColumn_0(l_geographicMapCellPosition) + 1), jm_getRow_0(l_geographicMapCellPosition))
                if (jexc != 0) {
    return 0
    }
            }
            jm_getCellTypeAt_3__hAAO(NonPlayerTopViewCharacterBehavior__uget_geographicMapBehavior(this), l_geographicMapInterfaceArray, l_geographicMapCellTypeArray, l_nextTerrainGeographicMapCellPosition)
            if (jexc != 0) {
    return 0
    }
            var l_hasSolidBlock int64 = jm_hasSolidBlock_2__hAA(this, l_geographicMapInterfaceArray, l_geographicMapCellTypeArray)
            _ = l_hasSolidBlock
            if (jexc != 0) {
    return 0
    }
            if jt(jnot(l_hasSolidBlock)) {
                var l_terrainEvent int64 = jm_getNext_1__hO(TerrainEventCircularStaticPool__s_getInstance_0(), NonPlayerTopViewCharacterBehavior__uget_CLIFF(this))
                _ = l_terrainEvent
                if (jexc != 0) {
    return 0
    }
                jm_fireEvent_1__hO__xTerrainEvent(TerrainEventHandler__s_getInstance_1__hO__xAllBinaryLayer(l_layer), l_terrainEvent)
                if (jexc != 0) {
    return 0
    }
            }
        }
    return 0
    return 0
}
func NonPlayerTopViewCharacterBehavior__m_terrainMove_4__pOAII(this int64, p_layer int64, p_geographicMapInterfaceArray int64, p_x int64, p_y int64) int64 {
    var l_layer int64 = p_layer
    _ = l_layer
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_moveDXY_2__hII(l_layer, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

