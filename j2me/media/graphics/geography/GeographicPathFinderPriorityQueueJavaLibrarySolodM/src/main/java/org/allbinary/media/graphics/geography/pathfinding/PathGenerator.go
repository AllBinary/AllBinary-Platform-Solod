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
// jpackage org.allbinary.media.graphics.geography.pathfinding

// jclass PathGenerator extends Object implements PathGeneratorInterface
var PathGenerator__sinit int64 = 0
var PathGenerator__sv_SINGLETON int64 = 0
func PathGenerator__sget_SINGLETON() int64 {
    PathGenerator__clinit()
    return PathGenerator__sv_SINGLETON
    return 0
}
func PathGenerator__sset_SINGLETON(v int64) int64 {
    PathGenerator__clinit()
    PathGenerator__sv_SINGLETON = v
    return v
    return 0
}
func PathGenerator__clinit() int64 {
    if (PathGenerator__sinit != 0) {
        return 0
    }
    PathGenerator__sinit = 1
    Object__clinit()
    PathGenerator__sv_SINGLETON = PathGenerator__new_0()
    return 0
    return 0
}
func PathGenerator__initFields(this int64) int64 {
    return 0
    return 0
}
func PathGenerator__s_getInstance_0() int64 {
    PathGenerator__clinit()
        return PathGenerator__sget_SINGLETON()
    return 0
    return 0
}
func PathGenerator__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PathGenerator__initFields(this)
    return 0
    return 0
}
func PathGenerator__new_0() int64 {
    PathGenerator__clinit()
    var this int64 = jnew(jcid_PathGenerator, jsize_PathGenerator)
    _ = this
    PathGenerator__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathGenerator__m_init_2__pOI(this int64, p_geographicMapInterface int64, p_totalPaths int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_totalPaths int64 = p_totalPaths
    _ = l_totalPaths
    return 0
    return 0
}
func PathGenerator__m_getInstanceNoCache_3__pOOI(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_totalPaths int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_totalPaths int64 = p_totalPaths
    _ = l_totalPaths
        var l_geographicMapCellPositionBasicArrayList int64 = jm_create_3__hOOI__xBasicGeographicMap_PathFindingInfo_int(this, l_geographicMapInterface, l_pathFindingInfo, l_totalPaths)
        _ = l_geographicMapCellPositionBasicArrayList
        if (jexc != 0) {
    return 0
    }
        return l_geographicMapCellPositionBasicArrayList
    return 0
    return 0
}
func PathGenerator__m_createList_4__pOOOI(this int64, p_geographicMapInterface int64, p_geographicMapCellHistory int64, p_pathFindingInfo int64, p_totalPaths int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_geographicMapCellHistory int64 = p_geographicMapCellHistory
    _ = l_geographicMapCellHistory
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_totalPaths int64 = p_totalPaths
    _ = l_totalPaths
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathGenerator__m_create_3__pOOI(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_totalPaths int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_totalPaths int64 = p_totalPaths
    _ = l_totalPaths
        var l_startPathFindingNodeList int64 = jm_getStartPathFindingNodeList_0(l_pathFindingInfo)
        _ = l_startPathFindingNodeList
        if (jexc != 0) {
    return 0
    }
        var l_endPathFindingNodeList int64 = jm_getEndPathFindingNodeList_0(l_pathFindingInfo)
        _ = l_endPathFindingNodeList
        if (jexc != 0) {
    return 0
    }
        var l_geographicPathFinderInterface int64 = jm_getPathFinder_0(l_pathFindingInfo)
        _ = l_geographicPathFinderInterface
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPositionBasicArrayList int64 = jm_searchTotalPath_3__hOOI__xBasicArrayList_BasicArrayList_int(l_geographicPathFinderInterface, l_startPathFindingNodeList, l_endPathFindingNodeList, l_totalPaths)
        _ = l_geographicMapCellPositionBasicArrayList
        if (jexc != 0) {
    return 0
    }
        return l_geographicMapCellPositionBasicArrayList
    return 0
    return 0
}
func PathGenerator__m_createN_4__pOOIO(this int64, p_geographicMapInterface int64, p_pathFindingInfo int64, p_totalPaths int64, p_multipassState int64) int64 {
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_totalPaths int64 = p_totalPaths
    _ = l_totalPaths
    var l_multipassState int64 = p_multipassState
    _ = l_multipassState
        var l_startPathFindingNodeList int64 = jm_getStartPathFindingNodeList_0(l_pathFindingInfo)
        _ = l_startPathFindingNodeList
        if (jexc != 0) {
    return 0
    }
        var l_endPathFindingNodeList int64 = jm_getEndPathFindingNodeList_0(l_pathFindingInfo)
        _ = l_endPathFindingNodeList
        if (jexc != 0) {
    return 0
    }
        var l_geographicPathFinderInterface int64 = jm_getPathFinder_0(l_pathFindingInfo)
        _ = l_geographicPathFinderInterface
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPositionBasicArrayList int64 = jm_searchTotalPathN_4__hOOIO__xBasicArrayList_BasicArrayList_int_MultipassState(l_geographicPathFinderInterface, l_startPathFindingNodeList, l_endPathFindingNodeList, l_totalPaths, l_multipassState)
        _ = l_geographicMapCellPositionBasicArrayList
        if (jexc != 0) {
    return 0
    }
        return l_geographicMapCellPositionBasicArrayList
    return 0
    return 0
}
func PathGenerator__m_isValid_2__pOO(this int64, p_pathList int64, p_geographicMapCellHistory int64) int64 {
    var l_pathList int64 = p_pathList
    _ = l_pathList
    var l_geographicMapCellHistory int64 = p_geographicMapCellHistory
    _ = l_geographicMapCellHistory
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

