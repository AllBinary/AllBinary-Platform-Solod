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
// jpackage org.allbinary.android.input.motion.event

// jclass AnalogControllerConfigurationEventHandler extends BasicEventHandler
// jfield AnalogControllerConfigurationEventHandler list
var AnalogControllerConfigurationEventHandler__sinit int64 = 0
var AnalogControllerConfigurationEventHandler__sv_instance int64 = 0
func AnalogControllerConfigurationEventHandler__sget_instance() int64 {
    AnalogControllerConfigurationEventHandler__clinit()
    return AnalogControllerConfigurationEventHandler__sv_instance
    return 0
}
func AnalogControllerConfigurationEventHandler__sset_instance(v int64) int64 {
    AnalogControllerConfigurationEventHandler__clinit()
    AnalogControllerConfigurationEventHandler__sv_instance = v
    return v
    return 0
}
func AnalogControllerConfigurationEventHandler__clinit() int64 {
    if (AnalogControllerConfigurationEventHandler__sinit != 0) {
        return 0
    }
    AnalogControllerConfigurationEventHandler__sinit = 1
    BasicEventHandler__clinit()
    AnalogControllerConfigurationEventHandler__sv_instance = AnalogControllerConfigurationEventHandler__new_0()
    return 0
    return 0
}
func AnalogControllerConfigurationEventHandler__initFields(this int64) int64 {
    AnalogControllerConfigurationEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnalogControllerConfigurationEventHandler__s_getInstance_0() int64 {
    AnalogControllerConfigurationEventHandler__clinit()
        return AnalogControllerConfigurationEventHandler__sget_instance()
    return 0
    return 0
}
func AnalogControllerConfigurationEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AnalogControllerConfigurationEventHandler__initFields(this)
    return 0
    return 0
}
func AnalogControllerConfigurationEventHandler__new_0() int64 {
    AnalogControllerConfigurationEventHandler__clinit()
    var this int64 = jnew(jcid_AnalogControllerConfigurationEventHandler, jsize_AnalogControllerConfigurationEventHandler)
    _ = this
    AnalogControllerConfigurationEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnalogControllerConfigurationEventHandler__m_addListener_1__pO(this int64, p_analogControllerConfigurationEventListenerInterface int64) int64 {
    var l_analogControllerConfigurationEventListenerInterface int64 = p_analogControllerConfigurationEventListenerInterface
    _ = l_analogControllerConfigurationEventListenerInterface
        if jt(jnot(jm_contains_1__hO__xAnalogControllerConfigurationEventListenerInterface(AnalogControllerConfigurationEventHandler__uget_list(this), l_analogControllerConfigurationEventListenerInterface))) {
            jm_add_1__hO__xAnalogControllerConfigurationEventListenerInterface(AnalogControllerConfigurationEventHandler__uget_list(this), l_analogControllerConfigurationEventListenerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func AnalogControllerConfigurationEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(AnalogControllerConfigurationEventHandler__uget_list(this))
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
func AnalogControllerConfigurationEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(AnalogControllerConfigurationEventHandler__uget_list(this), l_eventListenerInterface)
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
func AnalogControllerConfigurationEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(AnalogControllerConfigurationEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N67668 bool = true
_ = jfirst_N67668
            for {
                jfirst_N67668 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_playerGameInput int64 = jr_aget(jgetf_objectArray(AnalogControllerConfigurationEventHandler__uget_list(this)), l_index)
                _ = l_playerGameInput
                if (jexc != 0) {
    break
    }
                jm_onAnalogControllerConfigurationEvent_1__hO__xAnalogControllerConfigurationEvent(l_playerGameInput, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(AnalogControllerConfigurationEventHandler__uget_logUtil(this), jgetf_EXCEPTION(AnalogControllerConfigurationEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func AnalogControllerConfigurationEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_analogControllerConfigurationEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_analogControllerConfigurationEventListenerInterface
        jm_onAnalogControllerConfigurationEvent_1__hO__xAnalogControllerConfigurationEvent(l_analogControllerConfigurationEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

