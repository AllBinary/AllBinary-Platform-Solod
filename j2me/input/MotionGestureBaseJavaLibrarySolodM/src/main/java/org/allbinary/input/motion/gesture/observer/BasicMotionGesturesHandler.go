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

// jclass BasicMotionGesturesHandler extends BasicEventHandler
var BasicMotionGesturesHandler__sinit int64 = 0
var BasicMotionGesturesHandler__sv_SINGLETON int64 = 0
func BasicMotionGesturesHandler__sget_SINGLETON() int64 {
    BasicMotionGesturesHandler__clinit()
    return BasicMotionGesturesHandler__sv_SINGLETON
    return 0
}
func BasicMotionGesturesHandler__sset_SINGLETON(v int64) int64 {
    BasicMotionGesturesHandler__clinit()
    BasicMotionGesturesHandler__sv_SINGLETON = v
    return v
    return 0
}
func BasicMotionGesturesHandler__clinit() int64 {
    if (BasicMotionGesturesHandler__sinit != 0) {
        return 0
    }
    BasicMotionGesturesHandler__sinit = 1
    BasicEventHandler__clinit()
    BasicMotionGesturesHandler__sv_SINGLETON = BasicMotionGesturesHandler__new_0()
    return 0
    return 0
}
func BasicMotionGesturesHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicMotionGesturesHandler__s_getInstance_0() int64 {
    BasicMotionGesturesHandler__clinit()
        return BasicMotionGesturesHandler__sget_SINGLETON()
    return 0
    return 0
}
func BasicMotionGesturesHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicMotionGesturesHandler__initFields(this)
    return 0
    return 0
}
func BasicMotionGesturesHandler__new_0() int64 {
    BasicMotionGesturesHandler__clinit()
    var this int64 = jnew(jcid_BasicMotionGesturesHandler, jsize_BasicMotionGesturesHandler)
    _ = this
    BasicMotionGesturesHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicMotionGesturesHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_baseMotionGestureEventListener int64 = l_eventListenerInterface
        _ = l_baseMotionGestureEventListener
        jm_onMotionGestureEvent_1__hO__xMotionGestureEvent(l_baseMotionGestureEventListener, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

