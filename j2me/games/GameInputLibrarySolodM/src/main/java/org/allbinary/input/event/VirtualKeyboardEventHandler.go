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
// jpackage org.allbinary.input.event

// jclass VirtualKeyboardEventHandler extends BasicEventHandler
// jfield VirtualKeyboardEventHandler SHOW_EVENT HIDE_EVENT
var VirtualKeyboardEventHandler__sinit int64 = 0
var VirtualKeyboardEventHandler__sv_gameKeyEventHandler int64 = 0
func VirtualKeyboardEventHandler__sget_gameKeyEventHandler() int64 {
    VirtualKeyboardEventHandler__clinit()
    return VirtualKeyboardEventHandler__sv_gameKeyEventHandler
    return 0
}
func VirtualKeyboardEventHandler__sset_gameKeyEventHandler(v int64) int64 {
    VirtualKeyboardEventHandler__clinit()
    VirtualKeyboardEventHandler__sv_gameKeyEventHandler = v
    return v
    return 0
}
func VirtualKeyboardEventHandler__clinit() int64 {
    if (VirtualKeyboardEventHandler__sinit != 0) {
        return 0
    }
    VirtualKeyboardEventHandler__sinit = 1
    BasicEventHandler__clinit()
    VirtualKeyboardEventHandler__sv_gameKeyEventHandler = VirtualKeyboardEventHandler__new_0()
    return 0
    return 0
}
func VirtualKeyboardEventHandler__initFields(this int64) int64 {
    VirtualKeyboardEventHandler__uset_SHOW_EVENT(this, VirtualKeyboardEvent__new_1(jgetf_TRUE(BooleanFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    VirtualKeyboardEventHandler__uset_HIDE_EVENT(this, VirtualKeyboardEvent__new_1(jgetf_FALSE(BooleanFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func VirtualKeyboardEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VirtualKeyboardEventHandler__initFields(this)
    return 0
    return 0
}
func VirtualKeyboardEventHandler__new_0() int64 {
    VirtualKeyboardEventHandler__clinit()
    var this int64 = jnew(jcid_VirtualKeyboardEventHandler, jsize_VirtualKeyboardEventHandler)
    _ = this
    VirtualKeyboardEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VirtualKeyboardEventHandler__s_getInstance_0() int64 {
    VirtualKeyboardEventHandler__clinit()
        return VirtualKeyboardEventHandler__sget_gameKeyEventHandler()
    return 0
    return 0
}
func VirtualKeyboardEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_virtualKeyboardEventListenerInterface int64 = l_eventListenerInterface
        _ = l_virtualKeyboardEventListenerInterface
        jm_onVirtualKeyboardEvent_1__hO__xVirtualKeyboardEvent(l_virtualKeyboardEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func VirtualKeyboardEventHandler__m_open_0(this int64) int64 {
        for {
            Thread__s_sleep_1__hI(120)
            if (jexc != 0) {
    break
    }
            jm_fireEvent_1__hO(this, VirtualKeyboardEventHandler__uget_SHOW_EVENT(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(VirtualKeyboardEventHandler__uget_logUtil(this), jgetf_EXCEPTION(VirtualKeyboardEventHandler__uget_commonStrings(this)), this, jr_literal(&jls_23f2f712a248, "open"), l_e)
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
func VirtualKeyboardEventHandler__m_close_0(this int64) int64 {
        for {
            Thread__s_sleep_1__hI(120)
            if (jexc != 0) {
    break
    }
            jm_fireEvent_1__hO(this, VirtualKeyboardEventHandler__uget_HIDE_EVENT(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(VirtualKeyboardEventHandler__uget_logUtil(this), jgetf_EXCEPTION(VirtualKeyboardEventHandler__uget_commonStrings(this)), this, jgetf_CLOSE(VirtualKeyboardEventHandler__uget_commonStrings(this)), l_e)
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
var jls_23f2f712a248 int64 = 0

