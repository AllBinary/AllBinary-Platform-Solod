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
// jpackage org.allbinary.media.graphics.geography.map.racetrack

// jclass RaceTrackStartPointUtil extends Object
var RaceTrackStartPointUtil__sinit int64 = 0
func RaceTrackStartPointUtil__clinit() int64 {
    if (RaceTrackStartPointUtil__sinit != 0) {
        return 0
    }
    RaceTrackStartPointUtil__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RaceTrackStartPointUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackStartPointUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RaceTrackStartPointUtil__initFields(this)
    return 0
}
func RaceTrackStartPointUtil__new_0() int64 {
    RaceTrackStartPointUtil__clinit()
    var this int64 = jnew(jcid_RaceTrackStartPointUtil, jsize_RaceTrackStartPointUtil)
    _ = this
    RaceTrackStartPointUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackStartPointUtil__s_get_3__pOOI(p_geographicMapInterface int64, p_pathFindingInfo int64, p_index int64) int64 {
    RaceTrackStartPointUtil__clinit()
    var l_geographicMapInterface int64 = p_geographicMapInterface
    _ = l_geographicMapInterface
    var l_pathFindingInfo int64 = p_pathFindingInfo
    _ = l_pathFindingInfo
    var l_index int64 = p_index
    _ = l_index
        var l_list int64 = jm_getStartPathFindingNodeList_0(l_pathFindingInfo)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_startPathFindingNode int64 = jm_get_1__hI(l_list, l_index)
        _ = l_startPathFindingNode
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPosition int64 = jgetf_geographicMapCellPosition(l_startPathFindingNode)
        _ = l_geographicMapCellPosition
        var l_point int64 = jm_getPoint_0(l_geographicMapCellPosition)
        _ = l_point
        if (jexc != 0) {
    return 0
    }
        return jm_createXY_2__hII(PointFactory__s_getInstance_0(), jm_getX_0(l_point), ji(jm_getY_0(l_point) + jm_getHalfCellHeight_0(jm_getAllBinaryTiledLayer_0(l_geographicMapInterface))))
    return 0
    return 0
}

