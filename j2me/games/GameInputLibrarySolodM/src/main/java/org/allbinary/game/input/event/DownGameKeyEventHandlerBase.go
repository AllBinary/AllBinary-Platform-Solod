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

// jclass DownGameKeyEventHandlerBase extends BasicEventHandler
// jfield DownGameKeyEventHandlerBase list
var DownGameKeyEventHandlerBase__sinit int64 = 0
var DownGameKeyEventHandlerBase__sv_TOTAL_LISTENERS int64 = 0
func DownGameKeyEventHandlerBase__sget_TOTAL_LISTENERS() int64 {
    DownGameKeyEventHandlerBase__clinit()
    return DownGameKeyEventHandlerBase__sv_TOTAL_LISTENERS
    return 0
}
func DownGameKeyEventHandlerBase__sset_TOTAL_LISTENERS(v int64) int64 {
    DownGameKeyEventHandlerBase__clinit()
    DownGameKeyEventHandlerBase__sv_TOTAL_LISTENERS = v
    return v
    return 0
}
var DownGameKeyEventHandlerBase__sv_LISTENER_LABEL int64 = 0
func DownGameKeyEventHandlerBase__sget_LISTENER_LABEL() int64 {
    DownGameKeyEventHandlerBase__clinit()
    return DownGameKeyEventHandlerBase__sv_LISTENER_LABEL
    return 0
}
func DownGameKeyEventHandlerBase__sset_LISTENER_LABEL(v int64) int64 {
    DownGameKeyEventHandlerBase__clinit()
    DownGameKeyEventHandlerBase__sv_LISTENER_LABEL = v
    return v
    return 0
}
func DownGameKeyEventHandlerBase__clinit() int64 {
    if (DownGameKeyEventHandlerBase__sinit != 0) {
        return 0
    }
    DownGameKeyEventHandlerBase__sinit = 1
    BasicEventHandler__clinit()
    DownGameKeyEventHandlerBase__sv_TOTAL_LISTENERS = jr_literal(&jls_3c432ee0025d, " Total PlayerGameInput Listeners: ")
    DownGameKeyEventHandlerBase__sv_LISTENER_LABEL = jr_literal(&jls_fba6761af894, " PlayerGameInput Listener: ")
    return 0
    return 0
}
func DownGameKeyEventHandlerBase__initFields(this int64) int64 {
    DownGameKeyEventHandlerBase__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DownGameKeyEventHandlerBase__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DownGameKeyEventHandlerBase__initFields(this)
    return 0
    return 0
}
func DownGameKeyEventHandlerBase__new_0() int64 {
    DownGameKeyEventHandlerBase__clinit()
    var this int64 = jnew(jcid_DownGameKeyEventHandlerBase, jsize_DownGameKeyEventHandlerBase)
    _ = this
    DownGameKeyEventHandlerBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DownGameKeyEventHandlerBase__m_addListener_1__pO(this int64, p_playerGameInput int64) int64 {
    var l_playerGameInput int64 = p_playerGameInput
    _ = l_playerGameInput
        if jt(jnot(jm_contains_1__hO__xPlayerGameInput(DownGameKeyEventHandlerBase__uget_list(this), l_playerGameInput))) {
            jm_add_1__hO__xPlayerGameInput(DownGameKeyEventHandlerBase__uget_list(this), l_playerGameInput)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DownGameKeyEventHandlerBase__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(DownGameKeyEventHandlerBase__uget_list(this))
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
func DownGameKeyEventHandlerBase__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(DownGameKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func DownGameKeyEventHandlerBase__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(DownGameKeyEventHandlerBase__uget_list(this), l_eventListenerInterface)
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
func DownGameKeyEventHandlerBase__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(DownGameKeyEventHandlerBase__uget_list(this))
        _ = l_index
            var jfirst_N68254 bool = true
_ = jfirst_N68254
            for {
                jfirst_N68254 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(DownGameKeyEventHandlerBase__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onDownGameKeyEvent_1__hO__xGameKeyEvent(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DownGameKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownGameKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func DownGameKeyEventHandlerBase__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_downGameKeyEventListenerInterface int64 = l_eventListenerInterface
        _ = l_downGameKeyEventListenerInterface
        jm_onDownGameKeyEvent_1__hO__xGameKeyEvent(l_downGameKeyEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DownGameKeyEventHandlerBase__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, BasicEventHandler__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, DownGameKeyEventHandlerBase__sget_TOTAL_LISTENERS())
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(DownGameKeyEventHandlerBase__uget_list(this)))
        if (jexc != 0) {
    return 0
    }
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_size int64 = jm_size_0(DownGameKeyEventHandlerBase__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < l_size)) {
            for {
                l_eventListenerInterface = jm_get_1__hI(DownGameKeyEventHandlerBase__uget_list(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, DownGameKeyEventHandlerBase__sget_LISTENER_LABEL())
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
                jm_put_4__hSOSU(DownGameKeyEventHandlerBase__uget_logUtil(this), jgetf_EXCEPTION(DownGameKeyEventHandlerBase__uget_commonStrings(this)), this, jgetf_TOSTRING(DownGameKeyEventHandlerBase__uget_commonStrings(this)), l_e)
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
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_3c432ee0025d int64 = 0
var jls_fba6761af894 int64 = 0

