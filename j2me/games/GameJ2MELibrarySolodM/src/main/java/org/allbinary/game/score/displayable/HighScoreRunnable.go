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
// jpackage org.allbinary.game.score.displayable

// jclass HighScoreRunnable extends ARunnable
// jfield HighScoreRunnable highScoresCanvas
var HighScoreRunnable__sinit int64 = 0
func HighScoreRunnable__clinit() int64 {
    if (HighScoreRunnable__sinit != 0) {
        return 0
    }
    HighScoreRunnable__sinit = 1
    ARunnable__clinit()
    return 0
    return 0
}
func HighScoreRunnable__initFields(this int64) int64 {
    return 0
    return 0
}
func HighScoreRunnable__init_1(this int64, p_highScoresCanvas int64) int64 {
    var l_highScoresCanvas int64 = p_highScoresCanvas
    _ = l_highScoresCanvas
    ARunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HighScoreRunnable__initFields(this)
        HighScoreRunnable__uset_highScoresCanvas(this, l_highScoresCanvas)
    return 0
    return 0
}
func HighScoreRunnable__new_1(p_highScoresCanvas int64) int64 {
    HighScoreRunnable__clinit()
    var this int64 = jnew(jcid_HighScoreRunnable, jsize_HighScoreRunnable)
    _ = this
    HighScoreRunnable__init_1(this, p_highScoresCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoreRunnable__m_run_0(this int64) int64 {
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_logUtil int64 = LogUtil__s_getInstance_0()
        _ = l_logUtil
        if (jexc != 0) {
    return 0
    }
        var l_highScoresCanvas int64 = HighScoreRunnable__uget_highScoresCanvas(this)
        _ = l_highScoresCanvas
        for {
            var l_isHTML int64 = J2MEUtil__s_isHTML_0()
            _ = l_isHTML
            if (jexc != 0) {
    break
    }
            if jt(jnot(l_isHTML)) {
                for jt(jnot(jgetf_hasPainted(l_highScoresCanvas))) {
                }
                jsetf_hasPainted(l_highScoresCanvas, 0)
            }
            var l_stringMaker int64 = StringMaker__new_0()
            _ = l_stringMaker
            if (jexc != 0) {
    break
    }
            var l_systemWrapper int64 = ABSystemWrapper__s_getInstance_0()
            _ = l_systemWrapper
            if (jexc != 0) {
    break
    }
            var l_currentTimeMillis int64 = jm_currentTimeMillis_0(l_systemWrapper)
            _ = l_currentTimeMillis
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(l_logUtil, jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(l_stringMaker, jr_literal(&jls_34bab2a9c0f3, "HighScoresCanvas - Request repaint to be sure: ")), l_currentTimeMillis)), this, jgetf_RUN(l_commonStrings))
            if (jexc != 0) {
    break
    }
            jm_onChangeRepaint_1__hO__xHighScoresCanvas(jgetf_repaintBehavior(l_highScoresCanvas), l_highScoresCanvas)
            if (jexc != 0) {
    break
    }
            if jt(jnot(l_isHTML)) {
                for jt(jnot(jgetf_hasPainted(l_highScoresCanvas))) {
                }
            }
            jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(l_logUtil, jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(l_stringMaker, jr_literal(&jls_bba7dfbdeab8, "HighScoresCanvas - Now that the canvas has completed repaint go ahead and fetch the scores: ")), l_currentTimeMillis)), this, jgetf_RUN(l_commonStrings))
            if (jexc != 0) {
    break
    }
            jm_executeUpdate_0(l_highScoresCanvas)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_34bab2a9c0f3 int64 = 0
var jls_bba7dfbdeab8 int64 = 0

