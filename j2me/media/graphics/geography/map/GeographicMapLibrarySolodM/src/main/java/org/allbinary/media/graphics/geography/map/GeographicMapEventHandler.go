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
// jpackage org.allbinary.media.graphics.geography.map

// jclass GeographicMapEventHandler extends BasicEventHandler
// jfield GeographicMapEventHandler list
var GeographicMapEventHandler__sinit int64 = 0
var GeographicMapEventHandler__sv_instance int64 = 0
func GeographicMapEventHandler__sget_instance() int64 {
    GeographicMapEventHandler__clinit()
    return GeographicMapEventHandler__sv_instance
    return 0
}
func GeographicMapEventHandler__sset_instance(v int64) int64 {
    GeographicMapEventHandler__clinit()
    GeographicMapEventHandler__sv_instance = v
    return v
    return 0
}
func GeographicMapEventHandler__clinit() int64 {
    if (GeographicMapEventHandler__sinit != 0) {
        return 0
    }
    GeographicMapEventHandler__sinit = 1
    BasicEventHandler__clinit()
    GeographicMapEventHandler__sv_instance = GeographicMapEventHandler__new_0()
    return 0
    return 0
}
func GeographicMapEventHandler__initFields(this int64) int64 {
    GeographicMapEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapEventHandler__s_getInstance_0() int64 {
    GeographicMapEventHandler__clinit()
        return GeographicMapEventHandler__sget_instance()
    return 0
    return 0
}
func GeographicMapEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeographicMapEventHandler__initFields(this)
    return 0
    return 0
}
func GeographicMapEventHandler__new_0() int64 {
    GeographicMapEventHandler__clinit()
    var this int64 = jnew(jcid_GeographicMapEventHandler, jsize_GeographicMapEventHandler)
    _ = this
    GeographicMapEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapEventHandler__m_addListener_1__pO(this int64, p_gameLayer int64) int64 {
    var l_gameLayer int64 = p_gameLayer
    _ = l_gameLayer
        if jt(jnot(jm_contains_1__hO__xAllBinaryGameLayer(GeographicMapEventHandler__uget_list(this), l_gameLayer))) {
            jm_add_1__hO__xAllBinaryGameLayer(GeographicMapEventHandler__uget_list(this), l_gameLayer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GeographicMapEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(GeographicMapEventHandler__uget_list(this))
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
func GeographicMapEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(GeographicMapEventHandler__uget_list(this), l_eventListenerInterface)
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
func GeographicMapEventHandler__m_fireEvent_0(this int64) int64 {
        {
            var l_index int64 = jm_size_0(GeographicMapEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N69961 bool = true
_ = jfirst_N69961
            for {
                jfirst_N69961 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_gameLayer int64 = jm_get_1__hI(GeographicMapEventHandler__uget_list(this), l_index)
                _ = l_gameLayer
                if (jexc != 0) {
    break
    }
                jm_move_0(l_gameLayer)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(GeographicMapEventHandler__uget_logUtil(this), jgetf_EXCEPTION(GeographicMapEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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

