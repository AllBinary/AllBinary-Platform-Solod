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

// jclass FinalPositionRaceTrackFactory extends Object
var FinalPositionRaceTrackFactory__sinit int64 = 0
var FinalPositionRaceTrackFactory__sv_FIRST_POSITION int64 = 0
func FinalPositionRaceTrackFactory__sget_FIRST_POSITION() int64 {
    FinalPositionRaceTrackFactory__clinit()
    return FinalPositionRaceTrackFactory__sv_FIRST_POSITION
    return 0
}
func FinalPositionRaceTrackFactory__sset_FIRST_POSITION(v int64) int64 {
    FinalPositionRaceTrackFactory__clinit()
    FinalPositionRaceTrackFactory__sv_FIRST_POSITION = v
    return v
    return 0
}
var FinalPositionRaceTrackFactory__sv_index int64 = 0
func FinalPositionRaceTrackFactory__sget_index() int64 {
    FinalPositionRaceTrackFactory__clinit()
    return FinalPositionRaceTrackFactory__sv_index
    return 0
}
func FinalPositionRaceTrackFactory__sset_index(v int64) int64 {
    FinalPositionRaceTrackFactory__clinit()
    FinalPositionRaceTrackFactory__sv_index = v
    return v
    return 0
}
func FinalPositionRaceTrackFactory__clinit() int64 {
    if (FinalPositionRaceTrackFactory__sinit != 0) {
        return 0
    }
    FinalPositionRaceTrackFactory__sinit = 1
    Object__clinit()
    FinalPositionRaceTrackFactory__sv_FIRST_POSITION = 1
    FinalPositionRaceTrackFactory__sv_index = FinalPositionRaceTrackFactory__sget_FIRST_POSITION()
    return 0
    return 0
}
func FinalPositionRaceTrackFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func FinalPositionRaceTrackFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FinalPositionRaceTrackFactory__initFields(this)
    return 0
    return 0
}
func FinalPositionRaceTrackFactory__new_0() int64 {
    FinalPositionRaceTrackFactory__clinit()
    var this int64 = jnew(jcid_FinalPositionRaceTrackFactory, jsize_FinalPositionRaceTrackFactory)
    _ = this
    FinalPositionRaceTrackFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FinalPositionRaceTrackFactory__s_getInstance_0() int64 {
    FinalPositionRaceTrackFactory__clinit()
        return ji(FinalPositionRaceTrackFactory__sset_index(ji(FinalPositionRaceTrackFactory__sget_index() + 1)) - 1)
    return 0
    return 0
}
func FinalPositionRaceTrackFactory__s_reset_0() int64 {
    FinalPositionRaceTrackFactory__clinit()
        FinalPositionRaceTrackFactory__sset_index(FinalPositionRaceTrackFactory__sget_FIRST_POSITION())
    return 0
    return 0
}

