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
// jpackage org.allbinary.layer.event

// jclass LayerManagerEventHandler extends BasicEventHandler
// jfield LayerManagerEventHandler list CREATE DELETE
var LayerManagerEventHandler__sinit int64 = 0
var LayerManagerEventHandler__sv_instance int64 = 0
func LayerManagerEventHandler__sget_instance() int64 {
    LayerManagerEventHandler__clinit()
    return LayerManagerEventHandler__sv_instance
    return 0
}
func LayerManagerEventHandler__sset_instance(v int64) int64 {
    LayerManagerEventHandler__clinit()
    LayerManagerEventHandler__sv_instance = v
    return v
    return 0
}
func LayerManagerEventHandler__clinit() int64 {
    if (LayerManagerEventHandler__sinit != 0) {
        return 0
    }
    LayerManagerEventHandler__sinit = 1
    BasicEventHandler__clinit()
    LayerManagerEventHandler__sv_instance = LayerManagerEventHandler__new_0()
    return 0
    return 0
}
func LayerManagerEventHandler__initFields(this int64) int64 {
    LayerManagerEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    LayerManagerEventHandler__uset_CREATE(this, jr_literal(&jls_1ebdea626d04, "Create"))
    if (jexc != 0) {
        return 0
    }
    LayerManagerEventHandler__uset_DELETE(this, jr_literal(&jls_a62d464f7d78, "Delete"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerManagerEventHandler__s_getInstance_0() int64 {
    LayerManagerEventHandler__clinit()
        return LayerManagerEventHandler__sget_instance()
    return 0
    return 0
}
func LayerManagerEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerManagerEventHandler__initFields(this)
    return 0
    return 0
}
func LayerManagerEventHandler__new_0() int64 {
    LayerManagerEventHandler__clinit()
    var this int64 = jnew(jcid_LayerManagerEventHandler, jsize_LayerManagerEventHandler)
    _ = this
    LayerManagerEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerManagerEventHandler__m_addListener_1__pO(this int64, p_layerManagerEventListener int64) int64 {
    var l_layerManagerEventListener int64 = p_layerManagerEventListener
    _ = l_layerManagerEventListener
        if jt(jnot(jm_contains_1__hO__xLayerManagerEventListener(LayerManagerEventHandler__uget_list(this), l_layerManagerEventListener))) {
            jm_add_1__hO__xLayerManagerEventListener(LayerManagerEventHandler__uget_list(this), l_layerManagerEventListener)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerManagerEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(LayerManagerEventHandler__uget_list(this))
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
func LayerManagerEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(LayerManagerEventHandler__uget_list(this), l_eventListenerInterface)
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
func LayerManagerEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(LayerManagerEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N68378 bool = true
_ = jfirst_N68378
            for {
                jfirst_N68378 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_layerManagerEventListener int64 = jr_aget(jgetf_objectArray(LayerManagerEventHandler__uget_list(this)), l_index)
                _ = l_layerManagerEventListener
                if (jexc != 0) {
    break
    }
                jm_onCreateLayerManagerEvent_1__hO__xLayerManagerEvent(l_layerManagerEventListener, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(LayerManagerEventHandler__uget_logUtil(this), jgetf_EXCEPTION(LayerManagerEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func LayerManagerEventHandler__m_fireDeleteEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(LayerManagerEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N68870 bool = true
_ = jfirst_N68870
            for {
                jfirst_N68870 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_layerManagerEventListener int64 = jr_aget(jgetf_objectArray(LayerManagerEventHandler__uget_list(this)), l_index)
                _ = l_layerManagerEventListener
                if (jexc != 0) {
    break
    }
                jm_onDeleteLayerManagerEvent_1__hO__xLayerManagerEvent(l_layerManagerEventListener, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(LayerManagerEventHandler__uget_logUtil(this), jgetf_EXCEPTION(LayerManagerEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
        var l_eventListenerInterfaceList int64 = LayerManagerEventHandler__uget_eventListenerInterfaceList(this)
        _ = l_eventListenerInterfaceList
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_layerManagerEventListenerInterface int64 = 0
        _ = l_layerManagerEventListenerInterface
        var l_listenerIndex int64 = 0
        _ = l_listenerIndex
        for jt(jb(l_listenerIndex < jm_size_0(l_eventListenerInterfaceList))) {
            for {
                l_eventListenerInterface = jr_aget(jgetf_objectArray(l_eventListenerInterfaceList), l_listenerIndex)
                if (jexc != 0) {
    break
    }
                l_layerManagerEventListenerInterface = (l_eventListenerInterface)
                jm_onDeleteLayerManagerEvent_1__hO__xLayerManagerEvent(l_layerManagerEventListenerInterface, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(LayerManagerEventHandler__uget_logUtil(this), jgetf_EXCEPTION(LayerManagerEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
                if (jexc != 0) {
    break
    }
            }
            if (jexc != 0) {
    break
    }
            l_listenerIndex = ji(l_listenerIndex + 1)
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManagerEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_layerManagerEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_layerManagerEventListenerInterface
        jm_onCreateLayerManagerEvent_1__hO__xLayerManagerEvent(l_layerManagerEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_1ebdea626d04 int64 = 0
var jls_a62d464f7d78 int64 = 0

