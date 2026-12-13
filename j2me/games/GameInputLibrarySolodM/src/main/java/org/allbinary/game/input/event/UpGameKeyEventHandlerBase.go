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

// jclass UpGameKeyEventHandlerBase extends BasicEventHandler
// jfield UpGameKeyEventHandlerBase list
var UpGameKeyEventHandlerBase__sinit int64 = 0
var UpGameKeyEventHandlerBase__sv_TOTAL_LISTENERS int64 = 0
func UpGameKeyEventHandlerBase__sget_TOTAL_LISTENERS() int64 {
    UpGameKeyEventHandlerBase__clinit()
    return UpGameKeyEventHandlerBase__sv_TOTAL_LISTENERS
    return 0
}
func UpGameKeyEventHandlerBase__sset_TOTAL_LISTENERS(v int64) int64 {
    UpGameKeyEventHandlerBase__clinit()
    UpGameKeyEventHandlerBase__sv_TOTAL_LISTENERS = v
    return v
    return 0
}
var UpGameKeyEventHandlerBase__sv_LISTENER_LABEL int64 = 0
func UpGameKeyEventHandlerBase__sget_LISTENER_LABEL() int64 {
    UpGameKeyEventHandlerBase__clinit()
    return UpGameKeyEventHandlerBase__sv_LISTENER_LABEL
    return 0
}
func UpGameKeyEventHandlerBase__sset_LISTENER_LABEL(v int64) int64 {
    UpGameKeyEventHandlerBase__clinit()
    UpGameKeyEventHandlerBase__sv_LISTENER_LABEL = v
    return v
    return 0
}
func UpGameKeyEventHandlerBase__clinit() int64 {
    if (UpGameKeyEventHandlerBase__sinit != 0) {
        return 0
    }
    UpGameKeyEventHandlerBase__sinit = 1
    BasicEventHandler__clinit()
    UpGameKeyEventHandlerBase__sv_TOTAL_LISTENERS = jr_literal(&jls_3c432ee0025d, " Total PlayerGameInput Listeners: ")
    UpGameKeyEventHandlerBase__sv_LISTENER_LABEL = jr_literal(&jls_fba6761af894, " PlayerGameInput Listener: ")
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__initFields(this int64) int64 {
    UpGameKeyEventHandlerBase__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UpGameKeyEventHandlerBase__initFields(this)
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__new_0() int64 {
    UpGameKeyEventHandlerBase__clinit()
    var this int64 = jnew(jcid_UpGameKeyEventHandlerBase, jsize_UpGameKeyEventHandlerBase)
    _ = this
    UpGameKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpGameKeyEventHandlerBase__m_addListener_1__pO(this int64, p_playerGameInput int64) int64 {
    var l_playerGameInput int64 = p_playerGameInput
    _ = l_playerGameInput
        if jt(jnot(jm_contains_1__hO__xPlayerGameInput(UpGameKeyEventHandlerBase__uget_list(this), l_playerGameInput))) {
            jm_add_1__hO__xPlayerGameInput(UpGameKeyEventHandlerBase__uget_list(this), l_playerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(UpGameKeyEventHandlerBase__uget_list(this))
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
func UpGameKeyEventHandlerBase__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(UpGameKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        BasicEventHandler__m_removeListenerSingleThreaded_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(UpGameKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func UpGameKeyEventHandlerBase__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(UpGameKeyEventHandlerBase__uget_list(this))
        _ = l_index
            var jfirst_N68264 bool = true
_ = jfirst_N68264
            for {
                jfirst_N68264 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(UpGameKeyEventHandlerBase__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onUpGameKeyEvent_1__hO__xGameKeyEvent(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(UpGameKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(UpGameKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func UpGameKeyEventHandlerBase__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_upGameKeyEventListenerInterface int64 = l_eventListenerInterface
        _ = l_upGameKeyEventListenerInterface
        jm_onUpGameKeyEvent_1__hO__xGameKeyEvent(l_upGameKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpGameKeyEventHandlerBase__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(UpGameKeyEventHandlerBase__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, BasicEventHandler__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, UpGameKeyEventHandlerBase__sget_TOTAL_LISTENERS())
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_size)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69155 bool = true
_ = jfirst_N69155
            for {
                if (!jfirst_N69155) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69155 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            for {
                var l_eventListenerInterface int64 = jm_get_1__hI(UpGameKeyEventHandlerBase__uget_list(this), l_index)
                _ = l_eventListenerInterface
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, UpGameKeyEventHandlerBase__sget_LISTENER_LABEL())
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jm_toString_0(l_eventListenerInterface))
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(UpGameKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(UpGameKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_TOSTRING(UpGameKeyEventHandlerBase__uget_commonStrings(this)), l_e)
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
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_3c432ee0025d int64 = 0
var jls_fba6761af894 int64 = 0

