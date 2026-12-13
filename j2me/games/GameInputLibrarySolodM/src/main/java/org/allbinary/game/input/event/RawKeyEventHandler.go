// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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

// jclass RawKeyEventHandler extends Object
// jfield RawKeyEventHandler logUtil eventListenerInterfaceList
var RawKeyEventHandler__sinit int64 = 0
var RawKeyEventHandler__sv_instance int64 = 0
func RawKeyEventHandler__sget_instance() int64 {
    RawKeyEventHandler__clinit()
    return RawKeyEventHandler__sv_instance
    return 0
}
func RawKeyEventHandler__sset_instance(v int64) int64 {
    RawKeyEventHandler__clinit()
    RawKeyEventHandler__sv_instance = v
    return v
    return 0
}
var RawKeyEventHandler__sv_TOTAL_LISTENERS int64 = 0
func RawKeyEventHandler__sget_TOTAL_LISTENERS() int64 {
    RawKeyEventHandler__clinit()
    return RawKeyEventHandler__sv_TOTAL_LISTENERS
    return 0
}
func RawKeyEventHandler__sset_TOTAL_LISTENERS(v int64) int64 {
    RawKeyEventHandler__clinit()
    RawKeyEventHandler__sv_TOTAL_LISTENERS = v
    return v
    return 0
}
var RawKeyEventHandler__sv_LISTENER_LABEL int64 = 0
func RawKeyEventHandler__sget_LISTENER_LABEL() int64 {
    RawKeyEventHandler__clinit()
    return RawKeyEventHandler__sv_LISTENER_LABEL
    return 0
}
func RawKeyEventHandler__sset_LISTENER_LABEL(v int64) int64 {
    RawKeyEventHandler__clinit()
    RawKeyEventHandler__sv_LISTENER_LABEL = v
    return v
    return 0
}
func RawKeyEventHandler__clinit() int64 {
    if (RawKeyEventHandler__sinit != 0) {
        return 0
    }
    RawKeyEventHandler__sinit = 1
    Object__clinit()
    RawKeyEventHandler__sv_instance = RawKeyEventHandler__new_0()
    RawKeyEventHandler__sv_TOTAL_LISTENERS = jr_literal(&jls_6a2633c29464, "Total Listeners: ")
    RawKeyEventHandler__sv_LISTENER_LABEL = jr_literal(&jls_881ccf4ea768, " Listener: ")
    return 0
    return 0
}
func RawKeyEventHandler__initFields(this int64) int64 {
    RawKeyEventHandler__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__s_getInstance_0() int64 {
    RawKeyEventHandler__clinit()
        return RawKeyEventHandler__sget_instance()
    return 0
    return 0
}
func RawKeyEventHandler__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RawKeyEventHandler__initFields(this)
        RawKeyEventHandler__uset_eventListenerInterfaceList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__new_0() int64 {
    RawKeyEventHandler__clinit()
    var this int64 = jnew(jcid_RawKeyEventHandler, jsize_RawKeyEventHandler)
    _ = this
    RawKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RawKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        RawKeyEventHandler__uset_eventListenerInterfaceList(this, BasicArrayListD__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__m_addListeners_1__pO(this int64, p_vector int64) int64 {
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
            var jfirst_N68223 bool = true
_ = jfirst_N68223
            for {
                if (!jfirst_N68223) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68223 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_eventListenerInterface = jm_get_1__hI(l_vector, l_index)
            if (jexc != 0) {
    break
    }
            jm_addListener_1__hO__xRawKeyEventListener(this, l_eventListenerInterface)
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
func RawKeyEventHandler__m_addListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        if jt(jnot(jm_contains_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface))) {
            jm_add_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RawKeyEventHandler__m_addListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        if jt(jnot(jm_contains_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface))) {
            jm_add_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func RawKeyEventHandler__m_removeListenerSingleThreaded_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xRawKeyEventListener(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__m_fireEvent_3__pIIZ(this int64, p_keyCode int64, p_deviceId int64, p_repeated int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_repeated int64 = p_repeated
    _ = l_repeated
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < jm_size_0(RawKeyEventHandler__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_process_4__hIIZO__xint_int_boolean_RawKeyEventListener(this, l_keyCode, l_deviceId, l_repeated, l_eventListenerInterface)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    break
    }
                jm_put_4__hSOSU(RawKeyEventHandler__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func RawKeyEventHandler__m_process_4__pIIZO(this int64, p_keyCode int64, p_deviceId int64, p_repeated int64, p_eventListenerInterface int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_repeated int64 = p_repeated
    _ = l_repeated
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_onEventRaw_3__hIIZ(l_eventListenerInterface, l_keyCode, l_deviceId, l_repeated)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RawKeyEventHandler__m_getEventListenerInterfaceListP_0(this int64) int64 {
        return RawKeyEventHandler__uget_eventListenerInterfaceList(this)
    return 0
    return 0
}
func RawKeyEventHandler__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, RawKeyEventHandler__sget_TOTAL_LISTENERS())
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_size_0(RawKeyEventHandler__uget_eventListenerInterfaceList(this)))
        if (jexc != 0) {
    return 0
    }
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < jm_size_0(RawKeyEventHandler__uget_eventListenerInterfaceList(this)))) {
            for {
                l_eventListenerInterface = jm_get_1__hI(RawKeyEventHandler__uget_eventListenerInterfaceList(this), l_index)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, RawKeyEventHandler__sget_LISTENER_LABEL())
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
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    break
    }
                jm_put_4__hSOSU(RawKeyEventHandler__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_TOSTRING(l_commonStrings), l_e)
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
var jls_6a2633c29464 int64 = 0
var jls_881ccf4ea768 int64 = 0

