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
// jfield PathFindingNodeCostInfoFactory pathFindingNodeCostInfoAdjacencyList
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
        PathFindingNodeCostInfoFactory__uset_pathFindingNodeCostInfoAdjacencyList(this, jr_newArray2(l_max, l_max))
        if (jexc != 0) {
    return 0
    }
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
        jm_getInstance_4__hOOLL__xGeographicMapCellPosition_GeographicMapCellPosition_long_long(this, l_goingToGeographicMapCellPosition, l_geographicMapCellPosition, l_costFromStart, l_costToEnd)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__m_getInstance_4__pOOLL(this int64, p_goingToGeographicMapCellPosition int64, p_geographicMapCellPosition int64, p_costFromStart int64, p_costToEnd int64) int64 {
    var l_goingToGeographicMapCellPosition int64 = p_goingToGeographicMapCellPosition
    _ = l_goingToGeographicMapCellPosition
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
    var l_costFromStart int64 = p_costFromStart
    _ = l_costFromStart
    var l_costToEnd int64 = p_costToEnd
    _ = l_costToEnd
        var l_pathFindingNodeCostInfo int64 = jm_getInstance_2__hOO__xGeographicMapCellPosition_GeographicMapCellPosition(this, l_goingToGeographicMapCellPosition, l_geographicMapCellPosition)
        _ = l_pathFindingNodeCostInfo
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_pathFindingNodeCostInfo == 0)) {
            l_pathFindingNodeCostInfo = PathFindingNodeCostInfo__new_2(l_costFromStart, l_costToEnd)
            if (jexc != 0) {
    return 0
    }
            jm_setCalculatedTotalCost_0(l_pathFindingNodeCostInfo)
            if (jexc != 0) {
    return 0
    }
            jr_aset(jr_aget(PathFindingNodeCostInfoFactory__uget_pathFindingNodeCostInfoAdjacencyList(this), jm_getId_0(l_geographicMapCellPosition)), jm_getId_0(l_goingToGeographicMapCellPosition), l_pathFindingNodeCostInfo)
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_setCostFromStart_1__hL(l_pathFindingNodeCostInfo, l_costFromStart)
            if (jexc != 0) {
    return 0
    }
            jm_setCostToEnd_1__hL(l_pathFindingNodeCostInfo, l_costToEnd)
            if (jexc != 0) {
    return 0
    }
            jm_setCalculatedTotalCost_0(l_pathFindingNodeCostInfo)
            if (jexc != 0) {
    return 0
    }
        }
        return l_pathFindingNodeCostInfo
    return 0
    return 0
}
func PathFindingNodeCostInfoFactory__m_getInstance_2__pOO(this int64, p_goingToFromGeographicMapCellPosition int64, p_geographicMapCellPosition int64) int64 {
    var l_goingToFromGeographicMapCellPosition int64 = p_goingToFromGeographicMapCellPosition
    _ = l_goingToFromGeographicMapCellPosition
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        return jr_aget(jr_aget(PathFindingNodeCostInfoFactory__uget_pathFindingNodeCostInfoAdjacencyList(this), jm_getId_0(l_geographicMapCellPosition)), jm_getId_0(l_goingToFromGeographicMapCellPosition))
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
        return jgetf_totalCostP(jm_getInstance_2__hOO__xGeographicMapCellPosition_GeographicMapCellPosition(this, l_comingFromGeographicMapCellPosition, l_geographicMapCellPosition))
    return 0
    return 0
}

