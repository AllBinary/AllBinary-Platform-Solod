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
// jpackage org.allbinary.game.input

// jclass CompleteMotionGestureInputEventHandler extends BasicEventHandler
// jfield CompleteMotionGestureInputEventHandler list
var CompleteMotionGestureInputEventHandler__sinit int64 = 0
var CompleteMotionGestureInputEventHandler__sv_SINGLETON int64 = 0
func CompleteMotionGestureInputEventHandler__sget_SINGLETON() int64 {
    CompleteMotionGestureInputEventHandler__clinit()
    return CompleteMotionGestureInputEventHandler__sv_SINGLETON
    return 0
}
func CompleteMotionGestureInputEventHandler__sset_SINGLETON(v int64) int64 {
    CompleteMotionGestureInputEventHandler__clinit()
    CompleteMotionGestureInputEventHandler__sv_SINGLETON = v
    return v
    return 0
}
func CompleteMotionGestureInputEventHandler__clinit() int64 {
    if (CompleteMotionGestureInputEventHandler__sinit != 0) {
        return 0
    }
    CompleteMotionGestureInputEventHandler__sinit = 1
    BasicEventHandler__clinit()
    CompleteMotionGestureInputEventHandler__sv_SINGLETON = CompleteMotionGestureInputEventHandler__new_0()
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__initFields(this int64) int64 {
    CompleteMotionGestureInputEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__s_getInstance_0() int64 {
    CompleteMotionGestureInputEventHandler__clinit()
        return CompleteMotionGestureInputEventHandler__sget_SINGLETON()
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CompleteMotionGestureInputEventHandler__initFields(this)
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__new_0() int64 {
    CompleteMotionGestureInputEventHandler__clinit()
    var this int64 = jnew(jcid_CompleteMotionGestureInputEventHandler, jsize_CompleteMotionGestureInputEventHandler)
    _ = this
    CompleteMotionGestureInputEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompleteMotionGestureInputEventHandler__m_addListener_1__pO(this int64, p_completeMotionGestureInputEventListener int64) int64 {
    var l_completeMotionGestureInputEventListener int64 = p_completeMotionGestureInputEventListener
    _ = l_completeMotionGestureInputEventListener
        if jt(jnot(jm_contains_1__hO__xCompleteMotionGestureInputEventListener(CompleteMotionGestureInputEventHandler__uget_list(this), l_completeMotionGestureInputEventListener))) {
            jm_add_1__hO__xCompleteMotionGestureInputEventListener(CompleteMotionGestureInputEventHandler__uget_list(this), l_completeMotionGestureInputEventListener)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(CompleteMotionGestureInputEventHandler__uget_list(this))
        if (jexc != 0) {
    return 0
    }
        BasicEventHandler__m_removeAllListeners_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(CompleteMotionGestureInputEventHandler__uget_list(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        BasicEventHandler__m_removeListener_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(CompleteMotionGestureInputEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N67801 bool = true
_ = jfirst_N67801
            for {
                jfirst_N67801 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_completeMotionGestureInputEventListener int64 = jr_aget(jgetf_objectArray(CompleteMotionGestureInputEventHandler__uget_list(this)), l_index)
                _ = l_completeMotionGestureInputEventListener
                if (jexc != 0) {
    break
    }
                jm_onCompleteMotionGestureInputEvent_1__hO__xCompleteMotionGestureInputEvent(l_completeMotionGestureInputEventListener, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(CompleteMotionGestureInputEventHandler__uget_logUtil(this), jgetf_EXCEPTION(CompleteMotionGestureInputEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
                if (jexc != 0) {
    break
    }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicEventHandler__m_fireEvent_1__hO__xAllBinaryEventObject(this, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CompleteMotionGestureInputEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_completeMotionGestureInputEventListenerInterface int64 = l_eventListenerInterface
        _ = l_completeMotionGestureInputEventListenerInterface
        jm_onCompleteMotionGestureInputEvent_1__hO__xCompleteMotionGestureInputEvent(l_completeMotionGestureInputEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

