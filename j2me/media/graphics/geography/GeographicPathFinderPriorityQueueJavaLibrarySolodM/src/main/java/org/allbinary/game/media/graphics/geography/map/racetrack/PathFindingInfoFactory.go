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
// jpackage org.allbinary.game.media.graphics.geography.map.racetrack

// jclass PathFindingInfoFactory extends BasePathFindingInfoFactory
// jfield PathFindingInfoFactory pathFindingInfo pathFinder
var PathFindingInfoFactory__sinit int64 = 0
var PathFindingInfoFactory__sv_instance int64 = 0
func PathFindingInfoFactory__sget_instance() int64 {
    PathFindingInfoFactory__clinit()
    return PathFindingInfoFactory__sv_instance
    return 0
}
func PathFindingInfoFactory__sset_instance(v int64) int64 {
    PathFindingInfoFactory__clinit()
    PathFindingInfoFactory__sv_instance = v
    return v
    return 0
}
var PathFindingInfoFactory__sv_MAX int64 = 0
func PathFindingInfoFactory__sget_MAX() int64 {
    PathFindingInfoFactory__clinit()
    return PathFindingInfoFactory__sv_MAX
    return 0
}
func PathFindingInfoFactory__sset_MAX(v int64) int64 {
    PathFindingInfoFactory__clinit()
    PathFindingInfoFactory__sv_MAX = v
    return v
    return 0
}
func PathFindingInfoFactory__clinit() int64 {
    if (PathFindingInfoFactory__sinit != 0) {
        return 0
    }
    PathFindingInfoFactory__sinit = 1
    BasePathFindingInfoFactory__clinit()
    PathFindingInfoFactory__sv_instance = PathFindingInfoFactory__new_0()
    PathFindingInfoFactory__sv_MAX = 32768
    return 0
    return 0
}
func PathFindingInfoFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func PathFindingInfoFactory__s_getInstance_0() int64 {
    PathFindingInfoFactory__clinit()
        return PathFindingInfoFactory__sget_instance()
    return 0
    return 0
}
func PathFindingInfoFactory__s_initMax_1__pI(p_max int64) int64 {
    PathFindingInfoFactory__clinit()
    var l_max int64 = p_max
    _ = l_max
        PathFindingInfoFactory__sset_MAX(l_max)
    return 0
    return 0
}
func PathFindingInfoFactory__init_0(this int64) int64 {
    BasePathFindingInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathFindingInfoFactory__initFields(this)
        PathFindingInfoFactory__uset_pathFindingInfo(this, PathFindingInfo__new_3(PathFindingNodeCostInfoFactory__new_1(PathFindingInfoFactory__sget_MAX()), BasicArrayListS__new_1(1), BasicArrayListS__new_1(1)))
        if (jexc != 0) {
    return 0
    }
        PathFindingInfoFactory__uset_pathFinder(this, PathFinder__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingInfoFactory__new_0() int64 {
    PathFindingInfoFactory__clinit()
    var this int64 = jnew(jcid_PathFindingInfoFactory, jsize_PathFindingInfoFactory)
    _ = this
    PathFindingInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingInfoFactory__m_getInstancePathFindingInfo_2__pOA(this int64, p_geographicMapInterface int64, p_mapArray int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
        var l_pathFindingInfo int64 = PathFindingInfo__new_3(jm_getPathFindingNodeCostInfoFactoryInterface_0(PathFindingInfoFactory__uget_pathFindingInfo(this)), BasicArrayListS__new_1(1), BasicArrayListS__new_1(1))
        _ = l_pathFindingInfo
        if (jexc != 0) {
    return 0
    }
        jm_init_0(RaceTrackRoadsGeographicMapCellHistoryFactory__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        jm_init_3__hOOA(this, l_geographicMapInterface, l_pathFindingInfo, l_mapArray)
        if (jexc != 0) {
    return 0
    }
        jm_init_1__hO__xBasicGeographicMap(PathFindingInfoFactory__uget_pathFinder(this), l_geographicMapInterface)
        if (jexc != 0) {
    return 0
    }
        jm_setPathFinder_1__hO(l_pathFindingInfo, PathFindingInfoFactory__uget_pathFinder(this))
        if (jexc != 0) {
    return 0
    }
        return l_pathFindingInfo
    return 0
    return 0
}
func PathFindingInfoFactory__m_init_3__pOOA(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
        BasePathFindingInfoFactory__m_init_3__hOOA(this, l_geographicMapInterface, l_pathFindingInfo, l_mapArray)
        if (jexc != 0) {
    return 0
    }
        jm_buildPathFindingNodes_3__hOOA(this, l_geographicMapInterface, l_pathFindingInfo, l_mapArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingInfoFactory__m_buildPathFindingNodesForCellPosition_4__pOOAO(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64, p_cellPosition int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
    return 0
    return 0
}
func PathFindingInfoFactory__m_buildPathFindingNodes_3__pOOA(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_mapArray int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_mapArray int64 = p_mapArray
    _ = l_mapArray
        var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(l_geographicMapInterface)
        _ = l_geographicMapCellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_allBinaryTiledLayer int64 = jm_getAllBinaryTiledLayer_0(l_geographicMapInterface)
        _ = l_allBinaryTiledLayer
        if (jexc != 0) {
    return 0
    }
        var l_totalColumns int64 = jm_getColumns_0(l_allBinaryTiledLayer)
        _ = l_totalColumns
        if (jexc != 0) {
    return 0
    }
        var l_totalRows int64 = jm_getRows_0(l_allBinaryTiledLayer)
        _ = l_totalRows
        if (jexc != 0) {
    return 0
    }
        {
            var l_column int64 = 0
        _ = l_column
            var jfirst_N71926 bool = true
_ = jfirst_N71926
            for {
                if (!jfirst_N71926) {
                    l_column = ji(l_column + 1)
                }
                jfirst_N71926 = false
                if (!jt(jb(l_column < l_totalColumns))) {
                    break
                }
            {
                var l_row int64 = 0
            _ = l_row
                var jfirst_N71934 bool = true
_ = jfirst_N71934
                for {
                    if (!jfirst_N71934) {
                        l_row = ji(l_row + 1)
                    }
                    jfirst_N71934 = false
                    if (!jt(jb(l_row < l_totalRows))) {
                        break
                    }
                jm_buildPathFindingNodesForCellPosition_4__hOOAU(this, l_geographicMapInterface, l_pathFindingInfo, l_mapArray, jm_getAt_2__hII(l_geographicMapCellPositionFactory, l_column, l_row))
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

