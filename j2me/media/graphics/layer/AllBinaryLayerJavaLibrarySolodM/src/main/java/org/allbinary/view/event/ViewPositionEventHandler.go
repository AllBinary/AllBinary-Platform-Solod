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
// jpackage org.allbinary.view.event

// jclass ViewPositionEventHandler extends BasicEventHandler
// jfield ViewPositionEventHandler list
var ViewPositionEventHandler__sinit int64 = 0
var ViewPositionEventHandler__sv_SINGLETON int64 = 0
func ViewPositionEventHandler__sget_SINGLETON() int64 {
    ViewPositionEventHandler__clinit()
    return ViewPositionEventHandler__sv_SINGLETON
    return 0
}
func ViewPositionEventHandler__sset_SINGLETON(v int64) int64 {
    ViewPositionEventHandler__clinit()
    ViewPositionEventHandler__sv_SINGLETON = v
    return v
    return 0
}
func ViewPositionEventHandler__clinit() int64 {
    if (ViewPositionEventHandler__sinit != 0) {
        return 0
    }
    ViewPositionEventHandler__sinit = 1
    BasicEventHandler__clinit()
    ViewPositionEventHandler__sv_SINGLETON = ViewPositionEventHandler__new_0()
    return 0
    return 0
}
func ViewPositionEventHandler__initFields(this int64) int64 {
    ViewPositionEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ViewPositionEventHandler__s_getInstance_0() int64 {
    ViewPositionEventHandler__clinit()
        return ViewPositionEventHandler__sget_SINGLETON()
    return 0
    return 0
}
func ViewPositionEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ViewPositionEventHandler__initFields(this)
    return 0
    return 0
}
func ViewPositionEventHandler__new_0() int64 {
    ViewPositionEventHandler__clinit()
    var this int64 = jnew(jcid_ViewPositionEventHandler, jsize_ViewPositionEventHandler)
    _ = this
    ViewPositionEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ViewPositionEventHandler__m_addListener_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jnot(jm_contains_1__hO__xAllBinaryLayer(ViewPositionEventHandler__uget_list(this), l_layerInterface))) {
            jm_add_1__hO__xAllBinaryLayer(ViewPositionEventHandler__uget_list(this), l_layerInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ViewPositionEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(ViewPositionEventHandler__uget_list(this))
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
func ViewPositionEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(ViewPositionEventHandler__uget_list(this), l_eventListenerInterface)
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
func ViewPositionEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(ViewPositionEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N69686 bool = true
_ = jfirst_N69686
            for {
                jfirst_N69686 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_layerInterface int64 = jr_aget(jgetf_objectArray(ViewPositionEventHandler__uget_list(this)), l_index)
                _ = l_layerInterface
                if (jexc != 0) {
    break
    }
                jm_onChangeEvent_1__hO__xViewPositionEvent(l_layerInterface, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(ViewPositionEventHandler__uget_logUtil(this), jgetf_EXCEPTION(ViewPositionEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func ViewPositionEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_viewPositionEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_viewPositionEventListenerInterface
        jm_onChangeEvent_1__hO__xViewPositionEvent(l_viewPositionEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

