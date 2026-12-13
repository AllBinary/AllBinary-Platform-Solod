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

// jclass UpKeyEventHandlerBase extends BasicEventHandler
// jfield UpKeyEventHandlerBase list
var UpKeyEventHandlerBase__sinit int64 = 0
var UpKeyEventHandlerBase__sv_TOTAL_LISTENERS int64 = 0
func UpKeyEventHandlerBase__sget_TOTAL_LISTENERS() int64 {
    UpKeyEventHandlerBase__clinit()
    return UpKeyEventHandlerBase__sv_TOTAL_LISTENERS
    return 0
}
func UpKeyEventHandlerBase__sset_TOTAL_LISTENERS(v int64) int64 {
    UpKeyEventHandlerBase__clinit()
    UpKeyEventHandlerBase__sv_TOTAL_LISTENERS = v
    return v
    return 0
}
var UpKeyEventHandlerBase__sv_LISTENER_LABEL int64 = 0
func UpKeyEventHandlerBase__sget_LISTENER_LABEL() int64 {
    UpKeyEventHandlerBase__clinit()
    return UpKeyEventHandlerBase__sv_LISTENER_LABEL
    return 0
}
func UpKeyEventHandlerBase__sset_LISTENER_LABEL(v int64) int64 {
    UpKeyEventHandlerBase__clinit()
    UpKeyEventHandlerBase__sv_LISTENER_LABEL = v
    return v
    return 0
}
func UpKeyEventHandlerBase__clinit() int64 {
    if (UpKeyEventHandlerBase__sinit != 0) {
        return 0
    }
    UpKeyEventHandlerBase__sinit = 1
    BasicEventHandler__clinit()
    UpKeyEventHandlerBase__sv_TOTAL_LISTENERS = jr_literal(&jls_3c432ee0025d, " Total PlayerGameInput Listeners: ")
    UpKeyEventHandlerBase__sv_LISTENER_LABEL = jr_literal(&jls_fba6761af894, " PlayerGameInput Listener: ")
    return 0
    return 0
}
func UpKeyEventHandlerBase__initFields(this int64) int64 {
    UpKeyEventHandlerBase__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func UpKeyEventHandlerBase__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    UpKeyEventHandlerBase__initFields(this)
    return 0
    return 0
}
func UpKeyEventHandlerBase__new_0() int64 {
    UpKeyEventHandlerBase__clinit()
    var this int64 = jnew(jcid_UpKeyEventHandlerBase, jsize_UpKeyEventHandlerBase)
    _ = this
    UpKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func UpKeyEventHandlerBase__m_addListener_1__pO(this int64, p_playerGameInput int64) int64 {
    var l_playerGameInput int64 = p_playerGameInput
    _ = l_playerGameInput
        if jt(jnot(jm_contains_1__hO__xPlayerGameInput(UpKeyEventHandlerBase__uget_list(this), l_playerGameInput))) {
            jm_add_1__hO__xPlayerGameInput(UpKeyEventHandlerBase__uget_list(this), l_playerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func UpKeyEventHandlerBase__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(UpKeyEventHandlerBase__uget_list(this))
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
func UpKeyEventHandlerBase__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(UpKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func UpKeyEventHandlerBase__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(UpKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func UpKeyEventHandlerBase__m_fireEventForInteger_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(UpKeyEventHandlerBase__uget_list(this))
        _ = l_index
            var jfirst_N68218 bool = true
_ = jfirst_N68218
            for {
                jfirst_N68218 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(UpKeyEventHandlerBase__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onUpKeyEvent_1__hO__xInteger(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(UpKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(UpKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
        var l_index int64 = 0
        _ = l_index
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        for jt(jb(l_index < jm_size_0(UpKeyEventHandlerBase__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(UpKeyEventHandlerBase__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_processForInteger_2__hOO__xInteger_EventListenerInterface(this, l_eventObject, l_eventListenerInterface)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(UpKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(UpKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
                if (jexc != 0) {
    break
    }
            }
            if (jexc != 0) {
    break
    }
            l_index = ji(l_index + 1)
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpKeyEventHandlerBase__m_processForInteger_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_upKeyEventListenerInterface int64 = l_eventListenerInterface
        _ = l_upKeyEventListenerInterface
        jm_onUpKeyEvent_1__hO__xInteger(l_upKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func UpKeyEventHandlerBase__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, BasicEventHandler__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, UpKeyEventHandlerBase__sget_TOTAL_LISTENERS())
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(UpKeyEventHandlerBase__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69328 bool = true
_ = jfirst_N69328
            for {
                if (!jfirst_N69328) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69328 = false
                if (!jt(jb(l_index < jm_size_0(UpKeyEventHandlerBase__uget_list(this))))) {
                    break
                }
            for {
                var l_eventListenerInterface int64 = jm_get_1__hI(UpKeyEventHandlerBase__uget_list(this), l_index)
                _ = l_eventListenerInterface
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, UpKeyEventHandlerBase__sget_LISTENER_LABEL())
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
                jm_put_4__hSOSU(UpKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(UpKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_TOSTRING(UpKeyEventHandlerBase__uget_commonStrings(this)), l_e)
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

