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
// jpackage org.allbinary.game.midlet

// jclass DemoGameMidletEventHandler extends BasicEventHandler
var DemoGameMidletEventHandler__sinit int64 = 0
var DemoGameMidletEventHandler__sv_gameKeyEventHandler int64 = 0
func DemoGameMidletEventHandler__sget_gameKeyEventHandler() int64 {
    DemoGameMidletEventHandler__clinit()
    return DemoGameMidletEventHandler__sv_gameKeyEventHandler
    return 0
}
func DemoGameMidletEventHandler__sset_gameKeyEventHandler(v int64) int64 {
    DemoGameMidletEventHandler__clinit()
    DemoGameMidletEventHandler__sv_gameKeyEventHandler = v
    return v
    return 0
}
func DemoGameMidletEventHandler__clinit() int64 {
    if (DemoGameMidletEventHandler__sinit != 0) {
        return 0
    }
    DemoGameMidletEventHandler__sinit = 1
    BasicEventHandler__clinit()
    DemoGameMidletEventHandler__sv_gameKeyEventHandler = DemoGameMidletEventHandler__new_0()
    return 0
    return 0
}
func DemoGameMidletEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func DemoGameMidletEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DemoGameMidletEventHandler__initFields(this)
    return 0
    return 0
}
func DemoGameMidletEventHandler__new_0() int64 {
    DemoGameMidletEventHandler__clinit()
    var this int64 = jnew(jcid_DemoGameMidletEventHandler, jsize_DemoGameMidletEventHandler)
    _ = this
    DemoGameMidletEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoGameMidletEventHandler__s_getInstance_0() int64 {
    DemoGameMidletEventHandler__clinit()
        return DemoGameMidletEventHandler__sget_gameKeyEventHandler()
    return 0
    return 0
}
func DemoGameMidletEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_demoGameMidletEventListener int64 = l_eventListenerInterface
        _ = l_demoGameMidletEventListener
        jm_onDemoGameMidletEvent_1__hO__xDemoGameMidletEvent(l_demoGameMidletEventListener, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

