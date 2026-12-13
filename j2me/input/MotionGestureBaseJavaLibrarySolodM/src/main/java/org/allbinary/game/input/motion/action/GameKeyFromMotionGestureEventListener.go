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
// jpackage org.allbinary.game.input.motion.action

// jclass GameKeyFromMotionGestureEventListener extends CompleteMotionGestureInputEventListener
// jfield GameKeyFromMotionGestureEventListener logUtil previousGameKeyEvent
var GameKeyFromMotionGestureEventListener__sinit int64 = 0
func GameKeyFromMotionGestureEventListener__clinit() int64 {
    if (GameKeyFromMotionGestureEventListener__sinit != 0) {
        return 0
    }
    GameKeyFromMotionGestureEventListener__sinit = 1
    CompleteMotionGestureInputEventListener__clinit()
    return 0
    return 0
}
func GameKeyFromMotionGestureEventListener__initFields(this int64) int64 {
    GameKeyFromMotionGestureEventListener__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyFromMotionGestureEventListener__uset_previousGameKeyEvent(this, GameKeyEvent__sget_NONE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameKeyFromMotionGestureEventListener__init_0(this int64) int64 {
    CompleteMotionGestureInputEventListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameKeyFromMotionGestureEventListener__initFields(this)
    return 0
}
func GameKeyFromMotionGestureEventListener__new_0() int64 {
    GameKeyFromMotionGestureEventListener__clinit()
    var this int64 = jnew(jcid_GameKeyFromMotionGestureEventListener, jsize_GameKeyFromMotionGestureEventListener)
    _ = this
    GameKeyFromMotionGestureEventListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKeyFromMotionGestureEventListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyFromMotionGestureEventListener__m_onCompleteMotionGestureInputEvent_1__pO(this int64, p_completeMotionGestureInputEvent int64) int64 {
    var l_completeMotionGestureInputEvent int64 = p_completeMotionGestureInputEvent
    _ = l_completeMotionGestureInputEvent
        for {
            var l_gameKeyCompleteMotionGestureInputEvent int64 = l_completeMotionGestureInputEvent
            _ = l_gameKeyCompleteMotionGestureInputEvent
            var l_gameKeyEvent int64 = jm_getGameKeyEvent_0(l_gameKeyCompleteMotionGestureInputEvent)
            _ = l_gameKeyEvent
            if (jexc != 0) {
    break
    }
            if jt(jb(l_gameKeyEvent != GameKeyFromMotionGestureEventListener__uget_previousGameKeyEvent(this))) {
                if jt(jb(GameKeyFromMotionGestureEventListener__uget_previousGameKeyEvent(this) != GameKeyEvent__sget_NONE())) {
                    jm_fireEvent_1__hO(UpGameKeyEventHandler__s_getInstance_0(), GameKeyFromMotionGestureEventListener__uget_previousGameKeyEvent(this))
                    if (jexc != 0) {
    break
    }
                }
                GameKeyFromMotionGestureEventListener__uset_previousGameKeyEvent(this, l_gameKeyEvent)
                if jt(jb(jt(jb(l_gameKeyEvent != 0)) && jt(jb(l_gameKeyEvent != GameKeyEvent__sget_NONE())))) {
                    jm_fireEvent_1__hO__xGameKeyEvent(DownGameKeyEventHandler__s_getInstance_0(), l_gameKeyEvent)
                    if (jexc != 0) {
    break
    }
                }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(GameKeyFromMotionGestureEventListener__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_33f6ade94b6f, "onCompleteMotionGestureInputEvent"), l_e)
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
var jls_33f6ade94b6f int64 = 0

