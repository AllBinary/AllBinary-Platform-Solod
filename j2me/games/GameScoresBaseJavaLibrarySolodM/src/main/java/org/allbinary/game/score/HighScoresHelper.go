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

// jclass HighScoresHelper extends HighScoresHelperBase
// jfield HighScoresHelper circularIndexUtil lastIndex
var HighScoresHelper__sinit int64 = 0
func HighScoresHelper__clinit() int64 {
    if (HighScoresHelper__sinit != 0) {
        return 0
    }
    HighScoresHelper__sinit = 1
    HighScoresHelperBase__clinit()
    return 0
    return 0
}
func HighScoresHelper__initFields(this int64) int64 {
    HighScoresHelper__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstanceAt_2__hII(0, 0))
    if (jexc != 0) {
        return 0
    }
    HighScoresHelper__uset_lastIndex(this, (-1))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HighScoresHelper__init_0(this int64) int64 {
    HighScoresHelperBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return HighScoresHelper__initFields(this)
    return 0
}
func HighScoresHelper__new_0() int64 {
    HighScoresHelper__clinit()
    var this int64 = jnew(jcid_HighScoresHelper, jsize_HighScoresHelper)
    _ = this
    HighScoresHelper__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoresHelper__m_setHighScoresArray_1__pA(this int64, p_highScoresArrayP int64) int64 {
    var l_highScoresArrayP int64 = p_highScoresArrayP
    _ = l_highScoresArrayP
        HighScoresHelperBase__m_setHighScoresArray_1__hA(this, l_highScoresArrayP)
        if (jexc != 0) {
    return 0
    }
        jm_setSize_1__hI(HighScoresHelper__uget_circularIndexUtil(this), jr_alen(HighScoresHelper__uget_highScoresArrayP(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoresHelper__m_getNextHighScores_0(this int64) int64 {
        var l_highScores int64 = jr_aget(HighScoresHelper__uget_highScoresArrayP(this), jm_getIndex_0(HighScoresHelper__uget_circularIndexUtil(this)))
        _ = l_highScores
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = 0
        _ = l_index
        for jt(jb(jt((jb(jt(jb(jm_getTotal_0(l_highScores) < 1)) || jt(jb(HighScoresHelper__uget_lastIndex(this) == jm_getIndex_0(HighScoresHelper__uget_circularIndexUtil(this))))))) && jt(jb(l_index < jr_alen(HighScoresHelper__uget_highScoresArrayP(this)))))) {
            jm_next_0(HighScoresHelper__uget_circularIndexUtil(this))
            if (jexc != 0) {
    break
    }
            l_highScores = jr_aget(HighScoresHelper__uget_highScoresArrayP(this), jm_getIndex_0(HighScoresHelper__uget_circularIndexUtil(this)))
            if (jexc != 0) {
    break
    }
            l_index = ji(l_index + 1)
        }
        if (jexc != 0) {
    return 0
    }
        HighScoresHelper__uset_lastIndex(this, jm_getIndex_0(HighScoresHelper__uget_circularIndexUtil(this)))
        if (jexc != 0) {
    return 0
    }
        return l_highScores
    return 0
    return 0
}
func HighScoresHelper__m_isAnyHighScores_0(this int64) int64 {
        if jt(jb(jr_alen(HighScoresHelper__uget_highScoresArrayP(this)) < 1)) {
            return 0
        }
        var l_anyScores int64 = 0
        _ = l_anyScores
        var l_highScores int64 = 0
        _ = l_highScores
        {
            var l_index int64 = ji(jr_alen(HighScoresHelper__uget_highScoresArrayP(this)) - 1)
        _ = l_index
            var jfirst_N67266 bool = true
_ = jfirst_N67266
            for {
                if (!jfirst_N67266) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N67266 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            l_highScores = jr_aget(HighScoresHelper__uget_highScoresArrayP(this), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getTotal_0(l_highScores) > 0)) {
                l_anyScores = 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_anyScores
    return 0
    return 0
}

