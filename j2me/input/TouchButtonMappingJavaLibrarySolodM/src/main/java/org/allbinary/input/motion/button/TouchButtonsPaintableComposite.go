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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonsPaintableComposite extends ProcessPaintable implements CompleteMotionGestureInputEventListenerInterface
// jfield TouchButtonsPaintableComposite logUtil commonStrings inputMappingInterface touchButtonsPaintable timeHelper released METHOD_NAME RELEASE FAST_REPEAT IGNORE
var TouchButtonsPaintableComposite__sinit int64 = 0
func TouchButtonsPaintableComposite__clinit() int64 {
    if (TouchButtonsPaintableComposite__sinit != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__sinit = 1
    ProcessPaintable__clinit()
    return 0
    return 0
}
func TouchButtonsPaintableComposite__initFields(this int64) int64 {
    TouchButtonsPaintableComposite__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_timeHelper(this, TimeDelayHelper__new_1(250))
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_released(this, 1)
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_METHOD_NAME(this, jr_literal(&jls_33f6ade94b6f, "onCompleteMotionGestureInputEvent"))
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_RELEASE(this, jr_literal(&jls_df1c47e93da8, "Ignoring: MotionGestureInput Release"))
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_FAST_REPEAT(this, jr_literal(&jls_c00d32d0efd8, "Ignoring: MotionGestureInput Repeated To Quickly"))
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__uset_IGNORE(this, jr_literal(&jls_82973f6563a0, "Ignoring: Until Released"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchButtonsPaintableComposite__init_2(this int64, p_inputMappingInterface int64, p_basicColor int64) int64 {
    var l_inputMappingInterface int64 = p_inputMappingInterface
    _ = l_inputMappingInterface
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    ProcessPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchButtonsPaintableComposite__initFields(this)
        TouchButtonsPaintableComposite__uset_inputMappingInterface(this, l_inputMappingInterface)
        jm_addListenerInterface_1__hO(CompleteMotionGestureInputEventHandler__s_getInstance_0(), this)
        if (jexc != 0) {
    return 0
    }
        TouchButtonsPaintableComposite__uset_touchButtonsPaintable(this, TouchButtonsMappingPaintable__new_1(l_basicColor))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonsPaintableComposite__new_2(p_inputMappingInterface int64, p_basicColor int64) int64 {
    TouchButtonsPaintableComposite__clinit()
    var this int64 = jnew(jcid_TouchButtonsPaintableComposite, jsize_TouchButtonsPaintableComposite)
    _ = this
    TouchButtonsPaintableComposite__init_2(this, p_inputMappingInterface, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TouchButtonsPaintableComposite__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TouchButtonsPaintableComposite__m_onCompleteMotionGestureInputEvent_1__pO(this int64, p_completeMotionGestureInputEvent int64) int64 {
    var l_completeMotionGestureInputEvent int64 = p_completeMotionGestureInputEvent
    _ = l_completeMotionGestureInputEvent
        for {
            jm_putF_3__hSOS(TouchButtonsPaintableComposite__uget_logUtil(this), jgetf_START(TouchButtonsPaintableComposite__uget_commonStrings(this)), this, jr_literal(&jls_33f6ade94b6f, "onCompleteMotionGestureInputEvent"))
            if (jexc != 0) {
    break
    }
            var l_touchMotionGestureFactory int64 = TouchMotionGestureFactory__s_getInstance_0()
            _ = l_touchMotionGestureFactory
            if (jexc != 0) {
    break
    }
            var l_gameKeyCompleteMotionGestureInputEvent int64 = l_completeMotionGestureInputEvent
            _ = l_gameKeyCompleteMotionGestureInputEvent
            var l_gameKey int64 = jm_getGameKey_0(l_gameKeyCompleteMotionGestureInputEvent)
            _ = l_gameKey
            if (jexc != 0) {
    break
    }
            var l_motionGestureInput int64 = jm_getMotionGestureInput_0(l_completeMotionGestureInputEvent)
            _ = l_motionGestureInput
            if (jexc != 0) {
    break
    }
            if jt(jb(l_motionGestureInput == jgetf_RELEASED(l_touchMotionGestureFactory))) {
                jm_putF_3__hSOS(TouchButtonsPaintableComposite__uget_logUtil(this), TouchButtonsPaintableComposite__uget_RELEASE(this), this, TouchButtonsPaintableComposite__uget_METHOD_NAME(this))
                if (jexc != 0) {
    break
    }
                TouchButtonsPaintableComposite__uset_released(this, 1)
                return 0
            }
            if jt(jb(jt(jb(l_motionGestureInput == jgetf_NO_MOTION(TouchMotionGestureFactory__s_getInstance_0()))) && jt(jnot(jm_isTimeTNT_0(TouchButtonsPaintableComposite__uget_timeHelper(this)))))) {
                jm_putF_3__hSOS(TouchButtonsPaintableComposite__uget_logUtil(this), TouchButtonsPaintableComposite__uget_FAST_REPEAT(this), this, TouchButtonsPaintableComposite__uget_METHOD_NAME(this))
                if (jexc != 0) {
    break
    }
                return 0
            }
            if jt(jnot(TouchButtonsPaintableComposite__uget_released(this))) {
                jm_putF_3__hSOS(TouchButtonsPaintableComposite__uget_logUtil(this), TouchButtonsPaintableComposite__uget_IGNORE(this), this, TouchButtonsPaintableComposite__uget_METHOD_NAME(this))
                if (jexc != 0) {
    break
    }
                return 0
            }
            TouchButtonsPaintableComposite__uset_released(this, 0)
            jm_putF_3__hSOS(TouchButtonsPaintableComposite__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_e88d718d6314, "GameKey: ")), jm_toString_1__hO__xGameKey(StringUtil__s_getInstance_0(), l_gameKey)), jr_literal(&jls_e75cfd2046c3, " MotionGestureInput: ")), jm_toString_1__hO__xMotionGestureInput(StringUtil__s_getInstance_0(), l_motionGestureInput))), this, TouchButtonsPaintableComposite__uget_METHOD_NAME(this))
            if (jexc != 0) {
    break
    }
            jm_processInputMapping_2__hOO__xGameKey_MotionGestureInput(TouchButtonsPaintableComposite__uget_inputMappingInterface(this), l_gameKey, l_motionGestureInput)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(TouchButtonsPaintableComposite__uget_logUtil(this), jgetf_EXCEPTION(TouchButtonsPaintableComposite__uget_commonStrings(this)), this, TouchButtonsPaintableComposite__uget_METHOD_NAME(this), l_e)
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
func TouchButtonsPaintableComposite__m_process_0(this int64) int64 {
        jm_removeListener_1__hO(CompleteMotionGestureInputEventHandler__s_getInstance_0(), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_33f6ade94b6f int64 = 0
var jls_df1c47e93da8 int64 = 0
var jls_c00d32d0efd8 int64 = 0
var jls_82973f6563a0 int64 = 0
var jls_e88d718d6314 int64 = 0
var jls_e75cfd2046c3 int64 = 0

