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
// jpackage org.allbinary.bounds.event

// jclass BoundsChangeEventHandler extends BasicEventHandler
var BoundsChangeEventHandler__sinit int64 = 0
var BoundsChangeEventHandler__sv_SINGLETON int64 = 0
func BoundsChangeEventHandler__sget_SINGLETON() int64 {
    BoundsChangeEventHandler__clinit()
    return BoundsChangeEventHandler__sv_SINGLETON
    return 0
}
func BoundsChangeEventHandler__sset_SINGLETON(v int64) int64 {
    BoundsChangeEventHandler__clinit()
    BoundsChangeEventHandler__sv_SINGLETON = v
    return v
    return 0
}
func BoundsChangeEventHandler__clinit() int64 {
    if (BoundsChangeEventHandler__sinit != 0) {
        return 0
    }
    BoundsChangeEventHandler__sinit = 1
    BasicEventHandler__clinit()
    BoundsChangeEventHandler__sv_SINGLETON = BoundsChangeEventHandler__new_0()
    return 0
    return 0
}
func BoundsChangeEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func BoundsChangeEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BoundsChangeEventHandler__initFields(this)
    return 0
    return 0
}
func BoundsChangeEventHandler__new_0() int64 {
    BoundsChangeEventHandler__clinit()
    var this int64 = jnew(jcid_BoundsChangeEventHandler, jsize_BoundsChangeEventHandler)
    _ = this
    BoundsChangeEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BoundsChangeEventHandler__s_getInstance_0() int64 {
    BoundsChangeEventHandler__clinit()
        return BoundsChangeEventHandler__sget_SINGLETON()
    return 0
    return 0
}
func BoundsChangeEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_boundsChangeEventListener int64 = l_eventListenerInterface
        _ = l_boundsChangeEventListener
        jm_onBoundsChangeEvent_1__hO__xBoundsChangeEvent(l_boundsChangeEventListener, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

