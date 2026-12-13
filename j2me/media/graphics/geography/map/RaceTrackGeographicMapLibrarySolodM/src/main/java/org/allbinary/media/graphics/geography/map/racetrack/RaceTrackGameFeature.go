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

// jclass RaceTrackGameFeature extends GameFeature
var RaceTrackGameFeature__sinit int64 = 0
var RaceTrackGameFeature__sv_MINI_MAP int64 = 0
func RaceTrackGameFeature__sget_MINI_MAP() int64 {
    RaceTrackGameFeature__clinit()
    return RaceTrackGameFeature__sv_MINI_MAP
    return 0
}
func RaceTrackGameFeature__sset_MINI_MAP(v int64) int64 {
    RaceTrackGameFeature__clinit()
    RaceTrackGameFeature__sv_MINI_MAP = v
    return v
    return 0
}
var RaceTrackGameFeature__sv_AUTO_FINISH_AI int64 = 0
func RaceTrackGameFeature__sget_AUTO_FINISH_AI() int64 {
    RaceTrackGameFeature__clinit()
    return RaceTrackGameFeature__sv_AUTO_FINISH_AI
    return 0
}
func RaceTrackGameFeature__sset_AUTO_FINISH_AI(v int64) int64 {
    RaceTrackGameFeature__clinit()
    RaceTrackGameFeature__sv_AUTO_FINISH_AI = v
    return v
    return 0
}
func RaceTrackGameFeature__clinit() int64 {
    if (RaceTrackGameFeature__sinit != 0) {
        return 0
    }
    RaceTrackGameFeature__sinit = 1
    GameFeature__clinit()
    RaceTrackGameFeature__sv_MINI_MAP = RaceTrackGameFeature__new_1(jr_literal(&jls_752ba422f0c6, "Mini Map"))
    RaceTrackGameFeature__sv_AUTO_FINISH_AI = RaceTrackGameFeature__new_1(jr_literal(&jls_548d3316159a, "Auto Finish AI"))
    return 0
    return 0
}
func RaceTrackGameFeature__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackGameFeature__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
        GameFeature__init_1(this, l_name)
        if (jexc != 0) {
    return 0
    }
        RaceTrackGameFeature__initFields(this)
    return 0
    return 0
}
func RaceTrackGameFeature__new_1(p_name int64) int64 {
    RaceTrackGameFeature__clinit()
    var this int64 = jnew(jcid_RaceTrackGameFeature, jsize_RaceTrackGameFeature)
    _ = this
    RaceTrackGameFeature__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_752ba422f0c6 int64 = 0
var jls_548d3316159a int64 = 0

