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
// jpackage org.allbinary.canvas

// jclass BaseGameStatistics extends Object
// jfield BaseGameStatistics timeDelayHelper updateDelayHelper totalRefreshes totalFrames gameTickTimeDelayHelper DEFAULT_SCALE_FACTOR NOT EMPTY_STRING STRING_ARRAY SPACE_CHAR PLUS_CHAR X_CHAR CHAR_ARRAY primitiveLongSingleton
var BaseGameStatistics__sinit int64 = 0
func BaseGameStatistics__clinit() int64 {
    if (BaseGameStatistics__sinit != 0) {
        return 0
    }
    BaseGameStatistics__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BaseGameStatistics__initFields(this int64) int64 {
    BaseGameStatistics__uset_timeDelayHelper(this, TimeDelayHelper__new_1(Integer__sget_MAX_VALUE()))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_updateDelayHelper(this, TimeDelayHelper__new_1(2000))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_gameTickTimeDelayHelper(this, GameTickTimeDelayHelperFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_DEFAULT_SCALE_FACTOR(this, jgetf_DEFAULT_SCALE_FACTOR(ScaleFactorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_NOT(this, jr_literal(&jls_68c500468992, "Not enough Time to Calculate"))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_EMPTY_STRING(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_STRING_ARRAY(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(10), 0, jr_literal(&jls_3e69a76cd784, " Total Time: ")), 1, BaseGameStatistics__uget_EMPTY_STRING(this)), 2, jr_literal(&jls_dc3c5a22f663, " Total Frames: ")), 3, BaseGameStatistics__uget_EMPTY_STRING(this)), 4, jr_literal(&jls_ca348d88e46c, " Frames/10 Sec: ")), 5, BaseGameStatistics__uget_EMPTY_STRING(this)), 6, jr_literal(&jls_9b331efe3dcd, " Total Paints: ")), 7, BaseGameStatistics__uget_EMPTY_STRING(this)), 8, jr_literal(&jls_f58a978e1114, " Paints/10 Sec: ")), 9, BaseGameStatistics__uget_EMPTY_STRING(this)))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_SPACE_CHAR(this, 32)
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_PLUS_CHAR(this, 43)
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_X_CHAR(this, 88)
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_CHAR_ARRAY(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(14), 0, 70), 1, 114), 2, 97), 3, 109), 4, 101), 5, 115), 6, 47), 7, 49), 8, 48), 9, 32), 10, 83), 11, 101), 12, 99), 13, 58)), 1, jr_aput(jr_aput(jr_newArray(2), 0, 88), 1, 88)), 2, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(14), 0, 80), 1, 97), 2, 105), 3, 110), 4, 116), 5, 115), 6, 47), 7, 49), 8, 48), 9, 32), 10, 83), 11, 101), 12, 99), 13, 58)), 3, jr_aput(jr_aput(jr_newArray(2), 0, 88), 1, 88)))
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__uset_primitiveLongSingleton(this, PrimitiveLongSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseGameStatistics__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BaseGameStatistics__initFields(this)
    return 0
    return 0
}
func BaseGameStatistics__new_0() int64 {
    BaseGameStatistics__clinit()
    var this int64 = jnew(jcid_BaseGameStatistics, jsize_BaseGameStatistics)
    _ = this
    BaseGameStatistics__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseGameStatistics__m_init_0(this int64) int64 {
        jm_setStartTimeTNT_0(BaseGameStatistics__uget_timeDelayHelper(this))
        if (jexc != 0) {
    return 0
    }
        BaseGameStatistics__uset_totalRefreshes(this, 0)
        BaseGameStatistics__uset_totalFrames(this, 0)
    return 0
    return 0
}
func BaseGameStatistics__m_add_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
    return 0
    return 0
}
func BaseGameStatistics__m_process_0(this int64) int64 {
    return 0
    return 0
}
func BaseGameStatistics__m_nextFrame_0(this int64) int64 {
        BaseGameStatistics__uset_totalFrames(this, jladd(BaseGameStatistics__uget_totalFrames(this), 1))
    return 0
    return 0
}
func BaseGameStatistics__m_nextRefresh_0(this int64) int64 {
        BaseGameStatistics__uset_totalRefreshes(this, jladd(BaseGameStatistics__uget_totalRefreshes(this), 1))
    return 0
    return 0
}
func BaseGameStatistics__m_getRefreshRate_0(this int64) int64 {
        var l_elapsed int64 = jm_getElapsed_1__hL(BaseGameStatistics__uget_timeDelayHelper(this), jgetf_startTime(BaseGameStatistics__uget_gameTickTimeDelayHelper(this)))
        _ = l_elapsed
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_elapsed > 1)) {
            var l_time int64 = jr_i16((jldiv(BaseGameStatistics__uget_totalRefreshes(this), (jlshr(l_elapsed, BaseGameStatistics__uget_DEFAULT_SCALE_FACTOR(this))))))
            _ = l_time
            return l_time
        } else {
            return 0
        }
    return 0
    return 0
}
func BaseGameStatistics__m_getTimeDelayHelper_0(this int64) int64 {
        return BaseGameStatistics__uget_timeDelayHelper(this)
    return 0
    return 0
}
func BaseGameStatistics__m_to2DCharArray_0(this int64) int64 {
        var l_totalTime int64 = jm_getElapsed_1__hL(BaseGameStatistics__uget_timeDelayHelper(this), jgetf_startTime(BaseGameStatistics__uget_gameTickTimeDelayHelper(this)))
        _ = l_totalTime
        if (jexc != 0) {
    return 0
    }
        l_totalTime = (jlshr(l_totalTime, BaseGameStatistics__uget_DEFAULT_SCALE_FACTOR(this)))
        if jt(jb(jt(jb(l_totalTime > 0)) && jt(jm_isTime_1__hL(BaseGameStatistics__uget_updateDelayHelper(this), jgetf_startTime(BaseGameStatistics__uget_gameTickTimeDelayHelper(this)))))) {
            var l_framesPerSec int64 = ji((jldiv(BaseGameStatistics__uget_totalFrames(this), l_totalTime)))
            _ = l_framesPerSec
            if jt(jb(l_framesPerSec < 10)) {
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 0, BaseGameStatistics__uget_SPACE_CHAR(this))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 1, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), l_framesPerSec))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_framesPerSec < 100)) {
                var l_tens int64 = jidiv(l_framesPerSec, 10)
                _ = l_tens
                var l_removeTens int64 = ji(l_tens * 10)
                _ = l_removeTens
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 0, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), l_tens))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 1, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), ji(l_framesPerSec - l_removeTens)))
                if (jexc != 0) {
    return 0
    }
            } else {
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 0, BaseGameStatistics__uget_PLUS_CHAR(this))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 1), 1, BaseGameStatistics__uget_PLUS_CHAR(this))
                if (jexc != 0) {
    return 0
    }
            }
            var l_refreshesPerSec int64 = ji((jldiv(BaseGameStatistics__uget_totalRefreshes(this), l_totalTime)))
            _ = l_refreshesPerSec
            if jt(jb(l_refreshesPerSec < 10)) {
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 0, BaseGameStatistics__uget_X_CHAR(this))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 1, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), l_refreshesPerSec))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_refreshesPerSec < 100)) {
                var l_tens int64 = jidiv(l_refreshesPerSec, 10)
                _ = l_tens
                var l_removeTens int64 = ji(l_tens * 10)
                _ = l_removeTens
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 0, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), jidiv(l_refreshesPerSec, 10)))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 1, jr_aget(jgetf_NUMBER_CHAR_ARRAY(BaseGameStatistics__uget_primitiveLongSingleton(this)), ji(l_refreshesPerSec - l_removeTens)))
                if (jexc != 0) {
    return 0
    }
            } else {
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 0, BaseGameStatistics__uget_PLUS_CHAR(this))
                if (jexc != 0) {
    return 0
    }
                jr_aset(jr_aget(BaseGameStatistics__uget_CHAR_ARRAY(this), 3), 1, BaseGameStatistics__uget_PLUS_CHAR(this))
                if (jexc != 0) {
    return 0
    }
            }
        }
        return BaseGameStatistics__uget_CHAR_ARRAY(this)
    return 0
    return 0
}
func BaseGameStatistics__m_toStringArray_0(this int64) int64 {
        var l_totalTime int64 = jm_getElapsed_1__hL(BaseGameStatistics__uget_timeDelayHelper(this), jgetf_startTime(BaseGameStatistics__uget_gameTickTimeDelayHelper(this)))
        _ = l_totalTime
        if (jexc != 0) {
    return 0
    }
        l_totalTime = (jldiv(l_totalTime, 10000))
        if jt(jb(l_totalTime > 0)) {
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 1, jr_strOfLong(l_totalTime))
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 3, jr_strOfLong(BaseGameStatistics__uget_totalFrames(this)))
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 5, jr_strOfLong(jldiv(BaseGameStatistics__uget_totalFrames(this), l_totalTime)))
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 7, jr_strOfLong(BaseGameStatistics__uget_totalRefreshes(this)))
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 9, jr_strOfLong(jldiv(BaseGameStatistics__uget_totalRefreshes(this), l_totalTime)))
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_string int64 = BaseGameStatistics__uget_EMPTY_STRING(this)
            _ = l_string
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 1, l_string)
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 3, l_string)
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 5, l_string)
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 7, l_string)
            if (jexc != 0) {
    return 0
    }
            jr_aset(BaseGameStatistics__uget_STRING_ARRAY(this), 9, l_string)
            if (jexc != 0) {
    return 0
    }
        }
        return BaseGameStatistics__uget_STRING_ARRAY(this)
    return 0
    return 0
}
func BaseGameStatistics__m_toStringAt_1__pL(this int64, p_totalTime int64) int64 {
    var l_totalTime int64 = p_totalTime
    _ = l_totalTime
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_aget(BaseGameStatistics__uget_STRING_ARRAY(this), 0))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, l_totalTime)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_aget(BaseGameStatistics__uget_STRING_ARRAY(this), 2))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, BaseGameStatistics__uget_totalFrames(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_aget(BaseGameStatistics__uget_STRING_ARRAY(this), 4))
        if (jexc != 0) {
    return 0
    }
        jm_appendlong_1__hL(l_stringBuffer, jldiv(BaseGameStatistics__uget_totalFrames(this), l_totalTime))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(BaseGameStatistics__uget_totalRefreshes(this) > 0)) {
            jm_append_1__hS(l_stringBuffer, jr_aget(BaseGameStatistics__uget_STRING_ARRAY(this), 6))
            if (jexc != 0) {
    return 0
    }
            jm_appendlong_1__hL(l_stringBuffer, BaseGameStatistics__uget_totalRefreshes(this))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_aget(BaseGameStatistics__uget_STRING_ARRAY(this), 8))
            if (jexc != 0) {
    return 0
    }
            jm_appendlong_1__hL(l_stringBuffer, jldiv(BaseGameStatistics__uget_totalRefreshes(this), l_totalTime))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func BaseGameStatistics__m_toString_0(this int64) int64 {
        var l_totalTime int64 = jm_getElapsed_1__hL(BaseGameStatistics__uget_timeDelayHelper(this), jgetf_startTime(BaseGameStatistics__uget_gameTickTimeDelayHelper(this)))
        _ = l_totalTime
        if (jexc != 0) {
    return 0
    }
        l_totalTime = (jldiv(l_totalTime, 1000))
        if jt(jb(l_totalTime > 0)) {
            return jm_toStringAt_1__hL(this, l_totalTime)
        } else {
            return BaseGameStatistics__uget_NOT(this)
        }
    return 0
    return 0
}
var jls_68c500468992 int64 = 0
var jls_3e69a76cd784 int64 = 0
var jls_dc3c5a22f663 int64 = 0
var jls_ca348d88e46c int64 = 0
var jls_9b331efe3dcd int64 = 0
var jls_f58a978e1114 int64 = 0

