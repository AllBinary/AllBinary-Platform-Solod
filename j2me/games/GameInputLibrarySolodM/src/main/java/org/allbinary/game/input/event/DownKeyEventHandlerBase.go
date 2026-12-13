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

// jclass DownKeyEventHandlerBase extends BasicEventHandler
// jfield DownKeyEventHandlerBase list
var DownKeyEventHandlerBase__sinit int64 = 0
var DownKeyEventHandlerBase__sv_TOTAL_LISTENERS int64 = 0
func DownKeyEventHandlerBase__sget_TOTAL_LISTENERS() int64 {
    DownKeyEventHandlerBase__clinit()
    return DownKeyEventHandlerBase__sv_TOTAL_LISTENERS
    return 0
}
func DownKeyEventHandlerBase__sset_TOTAL_LISTENERS(v int64) int64 {
    DownKeyEventHandlerBase__clinit()
    DownKeyEventHandlerBase__sv_TOTAL_LISTENERS = v
    return v
    return 0
}
var DownKeyEventHandlerBase__sv_LISTENER_LABEL int64 = 0
func DownKeyEventHandlerBase__sget_LISTENER_LABEL() int64 {
    DownKeyEventHandlerBase__clinit()
    return DownKeyEventHandlerBase__sv_LISTENER_LABEL
    return 0
}
func DownKeyEventHandlerBase__sset_LISTENER_LABEL(v int64) int64 {
    DownKeyEventHandlerBase__clinit()
    DownKeyEventHandlerBase__sv_LISTENER_LABEL = v
    return v
    return 0
}
func DownKeyEventHandlerBase__clinit() int64 {
    if (DownKeyEventHandlerBase__sinit != 0) {
        return 0
    }
    DownKeyEventHandlerBase__sinit = 1
    BasicEventHandler__clinit()
    DownKeyEventHandlerBase__sv_TOTAL_LISTENERS = jr_literal(&jls_3c432ee0025d, " Total PlayerGameInput Listeners: ")
    DownKeyEventHandlerBase__sv_LISTENER_LABEL = jr_literal(&jls_fba6761af894, " PlayerGameInput Listener: ")
    return 0
    return 0
}
func DownKeyEventHandlerBase__initFields(this int64) int64 {
    DownKeyEventHandlerBase__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DownKeyEventHandlerBase__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DownKeyEventHandlerBase__initFields(this)
    return 0
    return 0
}
func DownKeyEventHandlerBase__new_0() int64 {
    DownKeyEventHandlerBase__clinit()
    var this int64 = jnew(jcid_DownKeyEventHandlerBase, jsize_DownKeyEventHandlerBase)
    _ = this
    DownKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DownKeyEventHandlerBase__m_addListener_1__pO(this int64, p_playerGameInput int64) int64 {
    var l_playerGameInput int64 = p_playerGameInput
    _ = l_playerGameInput
        if jt(jnot(jm_contains_1__hO__xPlayerGameInput(DownKeyEventHandlerBase__uget_list(this), l_playerGameInput))) {
            jm_add_1__hO__xPlayerGameInput(DownKeyEventHandlerBase__uget_list(this), l_playerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DownKeyEventHandlerBase__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(DownKeyEventHandlerBase__uget_list(this))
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
func DownKeyEventHandlerBase__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(DownKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func DownKeyEventHandlerBase__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(DownKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func DownKeyEventHandlerBase__m_fireEventI_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(DownKeyEventHandlerBase__uget_list(this))
        _ = l_index
            var jfirst_N68394 bool = true
_ = jfirst_N68394
            for {
                jfirst_N68394 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(DownKeyEventHandlerBase__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onDownKey_1__hO__xInteger(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DownKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
        for jt(jb(l_index < jm_size_0(DownKeyEventHandlerBase__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(DownKeyEventHandlerBase__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_processI_2__hOO__xInteger_EventListenerInterface(this, l_eventObject, l_eventListenerInterface)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DownKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func DownKeyEventHandlerBase__m_fireEventForGameKeyEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        var l_size int64 = jm_size_0(DownKeyEventHandlerBase__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N69144 bool = true
_ = jfirst_N69144
            for {
                jfirst_N69144 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(DownKeyEventHandlerBase__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onDownKeyEvent_1__hO__xGameKeyEvent(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DownKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
        for jt(jb(l_index < jm_size_0(DownKeyEventHandlerBase__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(DownKeyEventHandlerBase__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_processEvent_2__hOO__xGameKeyEvent_EventListenerInterface(this, l_eventObject, l_eventListenerInterface)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DownKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func DownKeyEventHandlerBase__m_processI_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_downKeyEventListenerInterface int64 = l_eventListenerInterface
        _ = l_downKeyEventListenerInterface
        jm_onDownKey_1__hO__xInteger(l_downKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DownKeyEventHandlerBase__m_processEvent_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_downKeyEventListenerInterface int64 = l_eventListenerInterface
        _ = l_downKeyEventListenerInterface
        jm_onDownKeyEvent_1__hO__xGameKeyEvent(l_downKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DownKeyEventHandlerBase__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, BasicEventHandler__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, DownKeyEventHandlerBase__sget_TOTAL_LISTENERS())
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(DownKeyEventHandlerBase__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70442 bool = true
_ = jfirst_N70442
            for {
                if (!jfirst_N70442) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70442 = false
                if (!jt(jb(l_index < jm_size_0(DownKeyEventHandlerBase__uget_list(this))))) {
                    break
                }
            for {
                l_eventListenerInterface = jm_get_1__hI(DownKeyEventHandlerBase__uget_list(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, DownKeyEventHandlerBase__sget_LISTENER_LABEL())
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
                jm_put_4__hSOSU(DownKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_TOSTRING(DownKeyEventHandlerBase__uget_commonStrings(this)), l_e)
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

