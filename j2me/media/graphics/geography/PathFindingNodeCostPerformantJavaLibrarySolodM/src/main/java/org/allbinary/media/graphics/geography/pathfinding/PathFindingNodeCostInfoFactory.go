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
// jpackage org.allbinary.media.graphics.geography.pathfinding

// jclass PathFindingNodeCostInfoFactory extends PathFindingNodeCostInfoFactoryBase
var PathFindingNodeCostInfoFactory__sinit int64 = 0
func PathFindingNodeCostInfoFactory__clinit() int64 {
    if (PathFindingNodeCostInfoFactory__sinit != 0) {
        return 0
    }
    PathFindingNodeCostInfoFactory__sinit = 1
    PathFindingNodeCostInfoFactoryBase__clinit()
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__init_1(this int64, p_max int64) int64 {
    var l_max int64 = p_max
    _ = l_max
    PathFindingNodeCostInfoFactoryBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathFindingNodeCostInfoFactory__initFields(this)
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__new_1(p_max int64) int64 {
    PathFindingNodeCostInfoFactory__clinit()
    var this int64 = jnew(jcid_PathFindingNodeCostInfoFactory, jsize_PathFindingNodeCostInfoFactory)
    _ = this
    PathFindingNodeCostInfoFactory__init_1(this, p_max)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingNodeCostInfoFactory__m_create_5__pOOOLL(this int64, p_geographicMapInterface int64, p_goingToGeographicMapCellPosition int64, p_geographicMapCellPosition int64, p_costFromStart int64, p_costToEnd int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_goingToGeographicMapCellPosition int64 = p_goingToGeographicMapCellPosition
    _ = l_goingToGeographicMapCellPosition
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_costFromStart int64 = p_costFromStart
    _ = l_costFromStart
    var l_costToEnd int64 = p_costToEnd
    _ = l_costToEnd
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__m_getTotalCost_3__pOOO(this int64, p_geographicMapInterface int64, p_comingFromGeographicMapCellPosition int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_comingFromGeographicMapCellPosition int64 = p_comingFromGeographicMapCellPosition
    _ = l_comingFromGeographicMapCellPosition
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_geographicMapCellType int64 = jm_getCellTypeAt_1__hO__xGeographicMapCellPosition(l_geographicMapInterface, l_comingFromGeographicMapCellPosition)
        _ = l_geographicMapCellType
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellType2 int64 = jm_getCellTypeAt_1__hO__xGeographicMapCellPosition(l_geographicMapInterface, l_geographicMapCellPosition)
        _ = l_geographicMapCellType2
        if (jexc != 0) {
    return 0
    }
        var l_raceTrackGeographicMapCellType int64 = l_geographicMapCellType
        _ = l_raceTrackGeographicMapCellType
        var l_raceTrackGeographicMapCellType2 int64 = l_geographicMapCellType2
        _ = l_raceTrackGeographicMapCellType2
        return jladd(jm_getTravelCost_0(l_raceTrackGeographicMapCellType), jm_getTravelCost_0(l_raceTrackGeographicMapCellType2))
    return 0
    return 0
}

