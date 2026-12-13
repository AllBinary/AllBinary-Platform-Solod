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
// jpackage org.allbinary.logic.util.event.handler

// jclass BasicEventHandler extends Object implements BasicEventHandlerInterface
// jfield BasicEventHandler logUtil commonStrings eventStrings eventListenerInterfaceList
var BasicEventHandler__sinit int64 = 0
func BasicEventHandler__clinit() int64 {
    if (BasicEventHandler__sinit != 0) {
        return 0
    }
    BasicEventHandler__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicEventHandler__initFields(this int64) int64 {
    BasicEventHandler__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicEventHandler__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicEventHandler__uset_eventStrings(this, EventStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicEventHandler__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicEventHandler__initFields(this)
        BasicEventHandler__uset_eventListenerInterfaceList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__new_0() int64 {
    BasicEventHandler__clinit()
    var this int64 = jnew(jcid_BasicEventHandler, jsize_BasicEventHandler)
    _ = this
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicEventHandler__m_removeAllListeners_0(this int64) int64 {
        BasicEventHandler__uset_eventListenerInterfaceList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_addListeners_1__pO(this int64, p_vector int64) int64 {
    var l_vector int64 = p_vector
    _ = l_vector
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_size int64 = jm_size_0(l_vector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68515 bool = true
_ = jfirst_N68515
            for {
                if (!jfirst_N68515) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68515 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_eventListenerInterface = jm_get_1__hI(l_vector, l_index)
            if (jexc != 0) {
    break
    }
            jm_addListenerInterface_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_removeListeners_1__pO(this int64, p_vector int64) int64 {
    var l_vector int64 = p_vector
    _ = l_vector
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_size int64 = jm_size_0(l_vector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68815 bool = true
_ = jfirst_N68815
            for {
                if (!jfirst_N68815) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68815 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_eventListenerInterface = jm_get_1__hI(l_vector, l_index)
            if (jexc != 0) {
    break
    }
            jm_removeListener_1__hO__xEventListenerInterface(this, l_eventListenerInterface)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_addListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        if jt(jnot(jm_contains_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface))) {
            jm_add_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicEventHandler__m_addListenerInterface_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        if jt(jnot(jm_contains_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface))) {
            jm_add_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicEventHandler__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(BasicEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < jm_size_0(BasicEventHandler__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(BasicEventHandler__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_process_2__hOO__xAllBinaryEventObject_EventListenerInterface(this, l_eventObject, l_eventListenerInterface)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(BasicEventHandler__uget_logUtil(this), jgetf_EXCEPTION(BasicEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(BasicEventHandler__uget_eventStrings(this)), l_e)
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
func BasicEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_onEvent_1__hO__xAllBinaryEventObject(l_eventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicEventHandler__m_getEventListenerInterfaceListP_0(this int64) int64 {
        return BasicEventHandler__uget_eventListenerInterfaceList(this)
    return 0
    return 0
}
func BasicEventHandler__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_TOTAL_LISTENERS(BasicEventHandler__uget_eventStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(BasicEventHandler__uget_eventListenerInterfaceList(this)))
        if (jexc != 0) {
    return 0
    }
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < jm_size_0(BasicEventHandler__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(BasicEventHandler__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_LISTENER_LABEL(BasicEventHandler__uget_eventStrings(this)))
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
                jm_put_4__hSOSU(BasicEventHandler__uget_logUtil(this), jgetf_EXCEPTION(BasicEventHandler__uget_commonStrings(this)), this, jgetf_TOSTRING(BasicEventHandler__uget_commonStrings(this)), l_e)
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

