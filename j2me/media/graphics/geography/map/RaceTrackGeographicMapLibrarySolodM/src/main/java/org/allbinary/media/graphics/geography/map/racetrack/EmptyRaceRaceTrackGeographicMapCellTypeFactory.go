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

// jclass EmptyRaceRaceTrackGeographicMapCellTypeFactory extends RaceTrackGeographicMapCellTypeFactory
var EmptyRaceRaceTrackGeographicMapCellTypeFactory__sinit int64 = 0
var EmptyRaceRaceTrackGeographicMapCellTypeFactory__sv_instanceC int64 = 0
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__sget_instanceC() int64 {
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__clinit()
    return EmptyRaceRaceTrackGeographicMapCellTypeFactory__sv_instanceC
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__sset_instanceC(v int64) int64 {
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__clinit()
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__sv_instanceC = v
    return v
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__clinit() int64 {
    if (EmptyRaceRaceTrackGeographicMapCellTypeFactory__sinit != 0) {
        return 0
    }
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__sinit = 1
    RaceTrackGeographicMapCellTypeFactory__clinit()
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__sv_instanceC = EmptyRaceRaceTrackGeographicMapCellTypeFactory__new_0()
    return 0
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__s_getInstance_0() int64 {
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__clinit()
        return EmptyRaceRaceTrackGeographicMapCellTypeFactory__sget_instanceC()
    return 0
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__init_0(this int64) int64 {
    RaceTrackGeographicMapCellTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__initFields(this)
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        EmptyRaceRaceTrackGeographicMapCellTypeFactory__uset_EMPTY_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jgetf_EMPTY(l_commonStrings), 0, jgetf_MAX_NODE_COST(PathFindingNodeCostInfoData__s_getInstance_0()), 1))
        if (jexc != 0) {
    return 0
    }
        EmptyRaceRaceTrackGeographicMapCellTypeFactory__uset_EASY_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_4a65c2494c84, "Easy"), 19, 1, 0))
        if (jexc != 0) {
    return 0
    }
        EmptyRaceRaceTrackGeographicMapCellTypeFactory__uset_FINISH_LINE_ROAD_CELL_TYPE(this, EmptyRaceRaceTrackGeographicMapCellTypeFactory__uget_DEFAULT_FINISH_LINE_ROAD_CELL_TYPE(this))
    return 0
    return 0
}
func EmptyRaceRaceTrackGeographicMapCellTypeFactory__new_0() int64 {
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__clinit()
    var this int64 = jnew(jcid_EmptyRaceRaceTrackGeographicMapCellTypeFactory, jsize_EmptyRaceRaceTrackGeographicMapCellTypeFactory)
    _ = this
    EmptyRaceRaceTrackGeographicMapCellTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_4a65c2494c84 int64 = 0

