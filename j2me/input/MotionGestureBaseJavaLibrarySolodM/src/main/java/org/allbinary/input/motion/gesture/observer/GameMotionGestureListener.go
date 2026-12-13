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
// jpackage org.allbinary.input.motion.gesture.observer

// jclass GameMotionGestureListener extends Object implements MotionGestureEventListener
// jfield GameMotionGestureListener logUtil commonStrings motionGestureCollection touchGestureCollection signed
var GameMotionGestureListener__sinit int64 = 0
func GameMotionGestureListener__clinit() int64 {
    if (GameMotionGestureListener__sinit != 0) {
        return 0
    }
    GameMotionGestureListener__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func GameMotionGestureListener__initFields(this int64) int64 {
    GameMotionGestureListener__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameMotionGestureListener__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameMotionGestureListener__uset_motionGestureCollection(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    GameMotionGestureListener__uset_touchGestureCollection(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__init_1(this int64, p_signed int64) int64 {
    var l_signed int64 = p_signed
    _ = l_signed
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameMotionGestureListener__initFields(this)
        jm_putF_3__hSOS(GameMotionGestureListener__uget_logUtil(this), jgetf_START(GameMotionGestureListener__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(GameMotionGestureListener__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        GameMotionGestureListener__uset_signed(this, l_signed)
    return 0
    return 0
}
func GameMotionGestureListener__new_1(p_signed int64) int64 {
    GameMotionGestureListener__clinit()
    var this int64 = jnew(jcid_GameMotionGestureListener, jsize_GameMotionGestureListener)
    _ = this
    GameMotionGestureListener__init_1(this, p_signed)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameMotionGestureListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_NOT_IMPLEMENTED(GameMotionGestureListener__uget_commonStrings(this)), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onUpMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onDownMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onLeftMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onRightMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onDiagonalDownRightMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onDiagonalDownLeftMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onDiagonalUpRightMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onDiagonalUpLeftMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_onPressedMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        jm_add_1__hU(GameMotionGestureListener__uget_touchGestureCollection(this), jm_getMotionGesture_0(l_ev))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameMotionGestureListener__m_released_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        for {
            jm_add_1__hU(GameMotionGestureListener__uget_touchGestureCollection(this), jm_getMotionGesture_0(l_ev))
            if (jexc != 0) {
    break
    }
            jm_onMotionGestureCompleted_1__hO(GameMotionGestureListener__uget_signed(this), GameMotionGestureListener__uget_touchGestureCollection(this))
            if (jexc != 0) {
    break
    }
            jm_clear_0(GameMotionGestureListener__uget_touchGestureCollection(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_EXCEPTION_LABEL(GameMotionGestureListener__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(StringUtil__s_getInstance_0(), jm_getMotionGesture_0(l_ev)))
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(GameMotionGestureListener__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_3a105b3e2f62, "release"), l_e)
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
func GameMotionGestureListener__m_onScrolledMotionGestureEvent_1__pO(this int64, p_motionGestureEvent int64) int64 {
    var l_motionGestureEvent int64 = p_motionGestureEvent
    _ = l_motionGestureEvent
    return 0
    return 0
}
func GameMotionGestureListener__m_onMotionGestureEvent_1__pO(this int64, p_ev int64) int64 {
    var l_ev int64 = p_ev
    _ = l_ev
        for {
            var l_motionGestureInput int64 = jm_getMotionGesture_0(l_ev)
            _ = l_motionGestureInput
            if (jexc != 0) {
    break
    }
            if jt(jb(l_motionGestureInput == jgetf_PRESSED(TouchMotionGestureFactory__s_getInstance_0()))) {
                jm_onPressedMotionGestureEvent_1__hO__xMotionGestureEvent(this, l_ev)
                if (jexc != 0) {
    break
    }
            } else if jt(jb(l_motionGestureInput == jgetf_RELEASED(TouchMotionGestureFactory__s_getInstance_0()))) {
                jm_released_1__hO__xMotionGestureEvent(this, l_ev)
                if (jexc != 0) {
    break
    }
            } else {
                jm_add_1__hO__xMotionGestureInput(GameMotionGestureListener__uget_motionGestureCollection(this), l_motionGestureInput)
                if (jexc != 0) {
    break
    }
                jm_onMotionGestureCompleted_1__hO(GameMotionGestureListener__uget_signed(this), GameMotionGestureListener__uget_motionGestureCollection(this))
                if (jexc != 0) {
    break
    }
                jm_clear_0(GameMotionGestureListener__uget_motionGestureCollection(this))
                if (jexc != 0) {
    break
    }
                jm_clear_0(GameMotionGestureListener__uget_touchGestureCollection(this))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_EXCEPTION_LABEL(GameMotionGestureListener__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(StringUtil__s_getInstance_0(), jm_getMotionGesture_0(l_ev)))
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(GameMotionGestureListener__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_85adf8625f23, "onMotionGestureEvent"), l_e)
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
var jls_3a105b3e2f62 int64 = 0
var jls_85adf8625f23 int64 = 0

