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
// jpackage org.allbinary.game.score

// jclass RemoteErrorHighScoresSingletonFactory extends Object
var RemoteErrorHighScoresSingletonFactory__sinit int64 = 0
var RemoteErrorHighScoresSingletonFactory__sv_SINGLETON int64 = 0
func RemoteErrorHighScoresSingletonFactory__sget_SINGLETON() int64 {
    RemoteErrorHighScoresSingletonFactory__clinit()
    return RemoteErrorHighScoresSingletonFactory__sv_SINGLETON
    return 0
}
func RemoteErrorHighScoresSingletonFactory__sset_SINGLETON(v int64) int64 {
    RemoteErrorHighScoresSingletonFactory__clinit()
    RemoteErrorHighScoresSingletonFactory__sv_SINGLETON = v
    return v
    return 0
}
func RemoteErrorHighScoresSingletonFactory__clinit() int64 {
    if (RemoteErrorHighScoresSingletonFactory__sinit != 0) {
        return 0
    }
    RemoteErrorHighScoresSingletonFactory__sinit = 1
    Object__clinit()
    RemoteErrorHighScoresSingletonFactory__sv_SINGLETON = HighScores__new_3(jgetf_LOADING(CommonStrings__s_getInstance_0()), jr_literal(&jls_5c2999430208, "Remote High Scores Did Not Load"), jgetf_PERIODS(CommonStrings__s_getInstance_0()))
    return 0
    return 0
}
func RemoteErrorHighScoresSingletonFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func RemoteErrorHighScoresSingletonFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RemoteErrorHighScoresSingletonFactory__initFields(this)
    return 0
}
func RemoteErrorHighScoresSingletonFactory__new_0() int64 {
    RemoteErrorHighScoresSingletonFactory__clinit()
    var this int64 = jnew(jcid_RemoteErrorHighScoresSingletonFactory, jsize_RemoteErrorHighScoresSingletonFactory)
    _ = this
    RemoteErrorHighScoresSingletonFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RemoteErrorHighScoresSingletonFactory__s_getInstance_0() int64 {
    RemoteErrorHighScoresSingletonFactory__clinit()
        return RemoteErrorHighScoresSingletonFactory__sget_SINGLETON()
    return 0
    return 0
}
var jls_5c2999430208 int64 = 0

