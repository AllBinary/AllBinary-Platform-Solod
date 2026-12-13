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
// jpackage org.allbinary.layer.event

// jclass ScrollMapEventHandler extends BasicEventHandler
var ScrollMapEventHandler__sinit int64 = 0
var ScrollMapEventHandler__sv_SINGLETON int64 = 0
func ScrollMapEventHandler__sget_SINGLETON() int64 {
    ScrollMapEventHandler__clinit()
    return ScrollMapEventHandler__sv_SINGLETON
    return 0
}
func ScrollMapEventHandler__sset_SINGLETON(v int64) int64 {
    ScrollMapEventHandler__clinit()
    ScrollMapEventHandler__sv_SINGLETON = v
    return v
    return 0
}
func ScrollMapEventHandler__clinit() int64 {
    if (ScrollMapEventHandler__sinit != 0) {
        return 0
    }
    ScrollMapEventHandler__sinit = 1
    BasicEventHandler__clinit()
    ScrollMapEventHandler__sv_SINGLETON = ScrollMapEventHandler__new_0()
    return 0
    return 0
}
func ScrollMapEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func ScrollMapEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScrollMapEventHandler__initFields(this)
    return 0
    return 0
}
func ScrollMapEventHandler__new_0() int64 {
    ScrollMapEventHandler__clinit()
    var this int64 = jnew(jcid_ScrollMapEventHandler, jsize_ScrollMapEventHandler)
    _ = this
    ScrollMapEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScrollMapEventHandler__s_getInstance_0() int64 {
    ScrollMapEventHandler__clinit()
        return ScrollMapEventHandler__sget_SINGLETON()
    return 0
    return 0
}
func ScrollMapEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_scrollMapEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_scrollMapEventListenerInterface
        jm_onMoveEvent_1__hO__xScrollMapEvent(l_scrollMapEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

