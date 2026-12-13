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

// jclass RaceTrackRoadsGeographicMapCellHistoryFactory extends Object
var RaceTrackRoadsGeographicMapCellHistoryFactory__sinit int64 = 0
var RaceTrackRoadsGeographicMapCellHistoryFactory__sv_geographicMapCellHistory int64 = 0
func RaceTrackRoadsGeographicMapCellHistoryFactory__sget_geographicMapCellHistory() int64 {
    RaceTrackRoadsGeographicMapCellHistoryFactory__clinit()
    return RaceTrackRoadsGeographicMapCellHistoryFactory__sv_geographicMapCellHistory
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__sset_geographicMapCellHistory(v int64) int64 {
    RaceTrackRoadsGeographicMapCellHistoryFactory__clinit()
    RaceTrackRoadsGeographicMapCellHistoryFactory__sv_geographicMapCellHistory = v
    return v
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__clinit() int64 {
    if (RaceTrackRoadsGeographicMapCellHistoryFactory__sinit != 0) {
        return 0
    }
    RaceTrackRoadsGeographicMapCellHistoryFactory__sinit = 1
    Object__clinit()
    RaceTrackRoadsGeographicMapCellHistoryFactory__sv_geographicMapCellHistory = GeographicMapCellHistory__new_0()
    return 0
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RaceTrackRoadsGeographicMapCellHistoryFactory__initFields(this)
    return 0
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__new_0() int64 {
    RaceTrackRoadsGeographicMapCellHistoryFactory__clinit()
    var this int64 = jnew(jcid_RaceTrackRoadsGeographicMapCellHistoryFactory, jsize_RaceTrackRoadsGeographicMapCellHistoryFactory)
    _ = this
    RaceTrackRoadsGeographicMapCellHistoryFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackRoadsGeographicMapCellHistoryFactory__s_getInstance_0() int64 {
    RaceTrackRoadsGeographicMapCellHistoryFactory__clinit()
        return RaceTrackRoadsGeographicMapCellHistoryFactory__sget_geographicMapCellHistory()
    return 0
    return 0
}

