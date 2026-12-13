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
// jpackage org.allbinary.media.graphics.geography.map.event

// jclass GeographicMapCellPositionEventHandler extends BasicEventHandler
// jfield GeographicMapCellPositionEventHandler list
var GeographicMapCellPositionEventHandler__sinit int64 = 0
var GeographicMapCellPositionEventHandler__sv_instance int64 = 0
func GeographicMapCellPositionEventHandler__sget_instance() int64 {
    GeographicMapCellPositionEventHandler__clinit()
    return GeographicMapCellPositionEventHandler__sv_instance
    return 0
}
func GeographicMapCellPositionEventHandler__sset_instance(v int64) int64 {
    GeographicMapCellPositionEventHandler__clinit()
    GeographicMapCellPositionEventHandler__sv_instance = v
    return v
    return 0
}
func GeographicMapCellPositionEventHandler__clinit() int64 {
    if (GeographicMapCellPositionEventHandler__sinit != 0) {
        return 0
    }
    GeographicMapCellPositionEventHandler__sinit = 1
    BasicEventHandler__clinit()
    GeographicMapCellPositionEventHandler__sv_instance = GeographicMapCellPositionEventHandler__new_0()
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__initFields(this int64) int64 {
    GeographicMapCellPositionEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__s_getInstance_0() int64 {
    GeographicMapCellPositionEventHandler__clinit()
        return GeographicMapCellPositionEventHandler__sget_instance()
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellPositionEventHandler__initFields(this)
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__new_0() int64 {
    GeographicMapCellPositionEventHandler__clinit()
    var this int64 = jnew(jcid_GeographicMapCellPositionEventHandler, jsize_GeographicMapCellPositionEventHandler)
    _ = this
    GeographicMapCellPositionEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellPositionEventHandler__m_addListener_1__pO(this int64, p_miniMapLayer int64) int64 {
    var l_miniMapLayer int64 = p_miniMapLayer
    _ = l_miniMapLayer
        if jt(jnot(jm_contains_1__hO__xMiniMapLayer(GeographicMapCellPositionEventHandler__uget_list(this), l_miniMapLayer))) {
            jm_add_1__hO__xMiniMapLayer(GeographicMapCellPositionEventHandler__uget_list(this), l_miniMapLayer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(GeographicMapCellPositionEventHandler__uget_list(this))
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
func GeographicMapCellPositionEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(GeographicMapCellPositionEventHandler__uget_list(this), l_eventListenerInterface)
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
func GeographicMapCellPositionEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(GeographicMapCellPositionEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N70527 bool = true
_ = jfirst_N70527
            for {
                jfirst_N70527 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_miniMapLayer int64 = jm_get_1__hI(GeographicMapCellPositionEventHandler__uget_list(this), l_index)
                _ = l_miniMapLayer
                if (jexc != 0) {
    break
    }
                jm_onGeographicMapCellPositionEvent_1__hO__xGeographicMapCellPositionEvent(l_miniMapLayer, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(GeographicMapCellPositionEventHandler__uget_logUtil(this), jgetf_EXCEPTION(GeographicMapCellPositionEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func GeographicMapCellPositionEventHandler__m_fireRemoveEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        var l_list int64 = GeographicMapCellPositionEventHandler__uget_eventListenerInterfaceList(this)
        _ = l_list
        {
            var l_index int64 = jm_size_0(GeographicMapCellPositionEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N70966 bool = true
_ = jfirst_N70966
            for {
                jfirst_N70966 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_miniMapLayer int64 = jm_get_1__hI(GeographicMapCellPositionEventHandler__uget_list(this), l_index)
                _ = l_miniMapLayer
                if (jexc != 0) {
    break
    }
                jm_onRemoveGeographicMapCellPositionEvent_1__hO__xGeographicMapCellPositionEvent(l_miniMapLayer, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(GeographicMapCellPositionEventHandler__uget_logUtil(this), jgetf_EXCEPTION(GeographicMapCellPositionEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
        var l_eventListenerInterface int64 = 0
        _ = l_eventListenerInterface
        var l_geographicMapCellPositionEventListenerInterface int64 = 0
        _ = l_geographicMapCellPositionEventListenerInterface
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71374 bool = true
_ = jfirst_N71374
            for {
                if (!jfirst_N71374) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71374 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            for {
                l_eventListenerInterface = jm_get_1__hI(l_list, l_index)
                if (jexc != 0) {
    break
    }
                l_geographicMapCellPositionEventListenerInterface = (l_eventListenerInterface)
                jm_onRemoveGeographicMapCellPositionEvent_1__hO__xGeographicMapCellPositionEvent(l_geographicMapCellPositionEventListenerInterface, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(GeographicMapCellPositionEventHandler__uget_logUtil(this), jgetf_EXCEPTION(GeographicMapCellPositionEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
    return 0
    return 0
}
func GeographicMapCellPositionEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_geographicMapCellPositionEventListenerInterface int64 = (l_eventListenerInterface)
        _ = l_geographicMapCellPositionEventListenerInterface
        jm_onGeographicMapCellPositionEvent_1__hO__xGeographicMapCellPositionEvent(l_geographicMapCellPositionEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

