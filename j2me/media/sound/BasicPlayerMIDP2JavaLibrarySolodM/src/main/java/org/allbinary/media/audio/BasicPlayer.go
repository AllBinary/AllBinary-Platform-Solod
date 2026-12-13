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
// jpackage org.allbinary.media.audio

// jclass BasicPlayer extends Object implements Player TimeBaseInterface Controllable2
// jfield BasicPlayer listenersList timeBase stateP loopCountP
var BasicPlayer__sinit int64 = 0
var BasicPlayer__sv_CONTROL_TYPE int64 = 0
func BasicPlayer__sget_CONTROL_TYPE() int64 {
    BasicPlayer__clinit()
    return BasicPlayer__sv_CONTROL_TYPE
    return 0
}
func BasicPlayer__sset_CONTROL_TYPE(v int64) int64 {
    BasicPlayer__clinit()
    BasicPlayer__sv_CONTROL_TYPE = v
    return v
    return 0
}
func BasicPlayer__clinit() int64 {
    if (BasicPlayer__sinit != 0) {
        return 0
    }
    BasicPlayer__sinit = 1
    Object__clinit()
    BasicPlayer__sv_CONTROL_TYPE = jr_literal(&jls_81783afb80e3, "ToneControl")
    return 0
    return 0
}
func BasicPlayer__initFields(this int64) int64 {
    BasicPlayer__uset_listenersList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicPlayer__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicPlayer__initFields(this)
        jm_setLoopCount_1__hI(this, 0)
        if (jexc != 0) {
    return 0
    }
        jm_setState_1__hI(this, Player__sget_UNREALIZED())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPlayer__new_0() int64 {
    BasicPlayer__clinit()
    var this int64 = jnew(jcid_BasicPlayer, jsize_BasicPlayer)
    _ = this
    BasicPlayer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicPlayer__m_getContentType_0(this int64) int64 {
        return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
    return 0
    return 0
}
func BasicPlayer__m_getControl_1__pS(this int64, p_controlType int64) int64 {
    var l_controlType int64 = p_controlType
    _ = l_controlType
        return NullControl__new_0()
    return 0
    return 0
}
func BasicPlayer__m_getControls_0(this int64) int64 {
        return jr_newArray(0)
    return 0
    return 0
}
func BasicPlayer__m_close_0(this int64) int64 {
    return 0
    return 0
}
func BasicPlayer__m_addPlayerListener_1__pO(this int64, p_playerListener int64) int64 {
    var l_playerListener int64 = p_playerListener
    _ = l_playerListener
        if jt(jnot(jm_contains_1__hO__xPlayerListener(BasicPlayer__uget_listenersList(this), l_playerListener))) {
            jm_add_1__hO__xPlayerListener(BasicPlayer__uget_listenersList(this), l_playerListener)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicPlayer__m_removePlayerListener_1__pO(this int64, p_playerListener int64) int64 {
    var l_playerListener int64 = p_playerListener
    _ = l_playerListener
        jm_remove_1__hO__xPlayerListener(BasicPlayer__uget_listenersList(this), l_playerListener)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPlayer__m_getState_0(this int64) int64 {
        return BasicPlayer__uget_stateP(this)
    return 0
    return 0
}
func BasicPlayer__m_setState_1__pI(this int64, p_state int64) int64 {
    var l_state int64 = p_state
    _ = l_state
        BasicPlayer__uset_stateP(this, l_state)
    return 0
    return 0
}
func BasicPlayer__m_getDuration_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func BasicPlayer__m_getMediaTime_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func BasicPlayer__m_getTimeBase_0(this int64) int64 {
        return BasicPlayer__uget_timeBase(this)
    return 0
    return 0
}
func BasicPlayer__m_setTimeBase_1__pO(this int64, p_timeBase int64) int64 {
    var l_timeBase int64 = p_timeBase
    _ = l_timeBase
        BasicPlayer__uset_timeBase(this, l_timeBase)
    return 0
    return 0
}
func BasicPlayer__m_deallocate_0(this int64) int64 {
    return 0
    return 0
}
func BasicPlayer__m_prefetch_0(this int64) int64 {
    return 0
    return 0
}
func BasicPlayer__m_realize_0(this int64) int64 {
    return 0
    return 0
}
func BasicPlayer__m_setLoopCount_1__pI(this int64, p_count int64) int64 {
    var l_count int64 = p_count
    _ = l_count
        BasicPlayer__uset_loopCountP(this, l_count)
    return 0
    return 0
}
func BasicPlayer__m_getLoopCount_0(this int64) int64 {
        return BasicPlayer__uget_loopCountP(this)
    return 0
    return 0
}
func BasicPlayer__m_setMediaTime_1__pL(this int64, p_now int64) int64 {
    var l_now int64 = p_now
    _ = l_now
        return 0
    return 0
    return 0
}
func BasicPlayer__m_start_0(this int64) int64 {
        jm_setState_1__hU(this, Player__sget_STARTED())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPlayer__m_stop_0(this int64) int64 {
        jm_setState_1__hI(this, Player__sget_PREFETCHED())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPlayer__m_setVolume_2__pII(this int64, p_leftVolume int64, p_rightVolume int64) int64 {
    var l_leftVolume int64 = p_leftVolume
    _ = l_leftVolume
    var l_rightVolume int64 = p_rightVolume
    _ = l_rightVolume
    return 0
    return 0
}
var jls_81783afb80e3 int64 = 0

