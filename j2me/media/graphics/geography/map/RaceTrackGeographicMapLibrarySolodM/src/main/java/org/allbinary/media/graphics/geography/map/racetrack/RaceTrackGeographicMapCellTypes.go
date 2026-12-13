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

// jclass RaceTrackGeographicMapCellTypes extends Object
// jfield RaceTrackGeographicMapCellTypes BOTTOM_LEFT_TURN_ROAD_CELL_TYPE BOTTOM_RIGHT_TURN_ROAD_CELL_TYPE TOP_LEFT_TURN_ROAD_CELL_TYPE TOP_RIGHT_TURN_ROAD_CELL_TYPE HORIZONTAL_STRAIGHT_ROAD_CELL_TYPE VERTICAL_STRAIGHT_ROAD_CELL_TYPE START_LINE_ROAD_CELL_TYPE DEFAULT_FINISH_LINE_ROAD_CELL_TYPE
var RaceTrackGeographicMapCellTypes__sinit int64 = 0
var RaceTrackGeographicMapCellTypes__sv_instance int64 = 0
func RaceTrackGeographicMapCellTypes__sget_instance() int64 {
    RaceTrackGeographicMapCellTypes__clinit()
    return RaceTrackGeographicMapCellTypes__sv_instance
    return 0
}
func RaceTrackGeographicMapCellTypes__sset_instance(v int64) int64 {
    RaceTrackGeographicMapCellTypes__clinit()
    RaceTrackGeographicMapCellTypes__sv_instance = v
    return v
    return 0
}
func RaceTrackGeographicMapCellTypes__clinit() int64 {
    if (RaceTrackGeographicMapCellTypes__sinit != 0) {
        return 0
    }
    RaceTrackGeographicMapCellTypes__sinit = 1
    Object__clinit()
    RaceTrackGeographicMapCellTypes__sv_instance = RaceTrackGeographicMapCellTypes__new_0()
    return 0
    return 0
}
func RaceTrackGeographicMapCellTypes__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackGeographicMapCellTypes__s_getInstance_0() int64 {
    RaceTrackGeographicMapCellTypes__clinit()
        return RaceTrackGeographicMapCellTypes__sget_instance()
    return 0
    return 0
}
func RaceTrackGeographicMapCellTypes__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RaceTrackGeographicMapCellTypes__initFields(this)
        RaceTrackGeographicMapCellTypes__uset_BOTTOM_LEFT_TURN_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_ac2b4ea00bed, "Bottom Left Turn"), 1, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_BOTTOM_RIGHT_TURN_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_b12b3a4da057, "Bottom Right Turn"), 2, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_TOP_LEFT_TURN_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_f7a545ff4a16, "Top Left Turn"), 3, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_TOP_RIGHT_TURN_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_d533c99a3491, "Top Right Turne"), 4, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_HORIZONTAL_STRAIGHT_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_8c87d051305d, "Horizontal Straight"), 5, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_VERTICAL_STRAIGHT_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_7aeee419be3c, "Vertical Straight"), 6, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_START_LINE_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_affb3a54927c, "Start Line"), 7, 1, 0))
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMapCellTypes__uset_DEFAULT_FINISH_LINE_ROAD_CELL_TYPE(this, RaceTrackGeographicMapCellType__new_4(jr_literal(&jls_e6d544703bbb, "Finish Line"), 8, 1, 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackGeographicMapCellTypes__new_0() int64 {
    RaceTrackGeographicMapCellTypes__clinit()
    var this int64 = jnew(jcid_RaceTrackGeographicMapCellTypes, jsize_RaceTrackGeographicMapCellTypes)
    _ = this
    RaceTrackGeographicMapCellTypes__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_ac2b4ea00bed int64 = 0
var jls_b12b3a4da057 int64 = 0
var jls_f7a545ff4a16 int64 = 0
var jls_d533c99a3491 int64 = 0
var jls_8c87d051305d int64 = 0
var jls_7aeee419be3c int64 = 0
var jls_affb3a54927c int64 = 0
var jls_e6d544703bbb int64 = 0

