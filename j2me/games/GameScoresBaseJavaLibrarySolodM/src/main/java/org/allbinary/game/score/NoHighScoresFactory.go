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

// jclass NoHighScoresFactory extends HighScoresBase
// jfield NoHighScoresFactory logUtil NO_HIGH_SCORES
var NoHighScoresFactory__sinit int64 = 0
var NoHighScoresFactory__sv_instance int64 = 0
func NoHighScoresFactory__sget_instance() int64 {
    NoHighScoresFactory__clinit()
    return NoHighScoresFactory__sv_instance
    return 0
}
func NoHighScoresFactory__sset_instance(v int64) int64 {
    NoHighScoresFactory__clinit()
    NoHighScoresFactory__sv_instance = v
    return v
    return 0
}
func NoHighScoresFactory__clinit() int64 {
    if (NoHighScoresFactory__sinit != 0) {
        return 0
    }
    NoHighScoresFactory__sinit = 1
    HighScoresBase__clinit()
    NoHighScoresFactory__sv_instance = NoHighScoresFactory__new_0()
    return 0
    return 0
}
func NoHighScoresFactory__initFields(this int64) int64 {
    NoHighScoresFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    NoHighScoresFactory__uset_NO_HIGH_SCORES(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NoHighScoresFactory__s_getInstance_0() int64 {
    NoHighScoresFactory__clinit()
        return NoHighScoresFactory__sget_instance()
    return 0
    return 0
}
func NoHighScoresFactory__init_0(this int64) int64 {
    HighScoresBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NoHighScoresFactory__initFields(this)
    return 0
    return 0
}
func NoHighScoresFactory__new_0() int64 {
    NoHighScoresFactory__clinit()
    var this int64 = jnew(jcid_NoHighScoresFactory, jsize_NoHighScoresFactory)
    _ = this
    NoHighScoresFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoHighScoresFactory__m_fetchHighScores_2__pOO(this int64, p_gameInfo int64, p_highScoresResultsListener int64) int64 {
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_highScoresResultsListener int64 = p_highScoresResultsListener
    _ = l_highScoresResultsListener
        jm_putF_3__hSOS(NoHighScoresFactory__uget_logUtil(this), jr_literal(&jls_3278fe31a785, "Getting No HighScores"), this, jr_literal(&jls_9d7787e57b0e, "fetchHighScores"))
        if (jexc != 0) {
    return 0
    }
        jm_setHighScoresArray_1__hA(l_highScoresResultsListener, NoHighScoresFactory__uget_NO_HIGH_SCORES(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func NoHighScoresFactory__m_createHighScoresHelper_0(this int64) int64 {
        return HighScoresHelperBase__new_0()
    return 0
    return 0
}
var jls_3278fe31a785 int64 = 0
var jls_9d7787e57b0e int64 = 0

