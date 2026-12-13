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
// jpackage org.allbinary.game.input.event

// jclass PressGameKeyEventHandler extends BasicEventHandler
// jfield PressGameKeyEventHandler list
var PressGameKeyEventHandler__sinit int64 = 0
var PressGameKeyEventHandler__sv_instance int64 = 0
func PressGameKeyEventHandler__sget_instance() int64 {
    PressGameKeyEventHandler__clinit()
    return PressGameKeyEventHandler__sv_instance
    return 0
}
func PressGameKeyEventHandler__sset_instance(v int64) int64 {
    PressGameKeyEventHandler__clinit()
    PressGameKeyEventHandler__sv_instance = v
    return v
    return 0
}
func PressGameKeyEventHandler__clinit() int64 {
    if (PressGameKeyEventHandler__sinit != 0) {
        return 0
    }
    PressGameKeyEventHandler__sinit = 1
    BasicEventHandler__clinit()
    PressGameKeyEventHandler__sv_instance = PressGameKeyEventHandler__new_0()
    return 0
    return 0
}
func PressGameKeyEventHandler__initFields(this int64) int64 {
    PressGameKeyEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PressGameKeyEventHandler__s_getInstance_0() int64 {
    PressGameKeyEventHandler__clinit()
        return PressGameKeyEventHandler__sget_instance()
    return 0
    return 0
}
func PressGameKeyEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PressGameKeyEventHandler__initFields(this)
    return 0
    return 0
}
func PressGameKeyEventHandler__new_0() int64 {
    PressGameKeyEventHandler__clinit()
    var this int64 = jnew(jcid_PressGameKeyEventHandler, jsize_PressGameKeyEventHandler)
    _ = this
    PressGameKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PressGameKeyEventHandler__m_addListener_1__pO(this int64, p_playerGameInput int64) int64 {
    var l_playerGameInput int64 = p_playerGameInput
    _ = l_playerGameInput
        if jt(jnot(jm_contains_1__hO__xPlayerGameInput(PressGameKeyEventHandler__uget_list(this), l_playerGameInput))) {
            jm_add_1__hO__xPlayerGameInput(PressGameKeyEventHandler__uget_list(this), l_playerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PressGameKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(PressGameKeyEventHandler__uget_list(this))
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
func PressGameKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(PressGameKeyEventHandler__uget_list(this), l_eventListenerInterface)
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
func PressGameKeyEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(PressGameKeyEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N68945 bool = true
_ = jfirst_N68945
            for {
                jfirst_N68945 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(PressGameKeyEventHandler__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onPressGameKeyEvent_1__hO__xGameKeyEvent(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(PressGameKeyEventHandler__uget_logUtil(this), jgetf_EXCEPTION(PressGameKeyEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func PressGameKeyEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_pressGameKeyEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_pressGameKeyEventListenerInterface
        jm_onPressGameKeyEvent_1__hO__xGameKeyEvent(l_pressGameKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

