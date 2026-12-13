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
// jpackage org.allbinary.game.combat.destroy.event

// jclass DestroyedEventHandler extends BasicEventHandler
// jfield DestroyedEventHandler list
var DestroyedEventHandler__sinit int64 = 0
var DestroyedEventHandler__sv_instance int64 = 0
func DestroyedEventHandler__sget_instance() int64 {
    DestroyedEventHandler__clinit()
    return DestroyedEventHandler__sv_instance
    return 0
}
func DestroyedEventHandler__sset_instance(v int64) int64 {
    DestroyedEventHandler__clinit()
    DestroyedEventHandler__sv_instance = v
    return v
    return 0
}
func DestroyedEventHandler__clinit() int64 {
    if (DestroyedEventHandler__sinit != 0) {
        return 0
    }
    DestroyedEventHandler__sinit = 1
    BasicEventHandler__clinit()
    DestroyedEventHandler__sv_instance = DestroyedEventHandler__new_0()
    return 0
    return 0
}
func DestroyedEventHandler__initFields(this int64) int64 {
    DestroyedEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DestroyedEventHandler__s_getInstance_0() int64 {
    DestroyedEventHandler__clinit()
        return DestroyedEventHandler__sget_instance()
    return 0
    return 0
}
func DestroyedEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DestroyedEventHandler__initFields(this)
    return 0
    return 0
}
func DestroyedEventHandler__new_0() int64 {
    DestroyedEventHandler__clinit()
    var this int64 = jnew(jcid_DestroyedEventHandler, jsize_DestroyedEventHandler)
    _ = this
    DestroyedEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DestroyedEventHandler__m_addListener_1__pO(this int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        if jt(jnot(jm_contains_1__hO__xCollidableDestroyableDamageableLayer(DestroyedEventHandler__uget_list(this), l_collidableDestroyableDamageableLayer))) {
            jm_add_1__hO__xCollidableDestroyableDamageableLayer(DestroyedEventHandler__uget_list(this), l_collidableDestroyableDamageableLayer)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func DestroyedEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(DestroyedEventHandler__uget_list(this))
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
func DestroyedEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(DestroyedEventHandler__uget_list(this), l_eventListenerInterface)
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
func DestroyedEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(DestroyedEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N74330 bool = true
_ = jfirst_N74330
            for {
                jfirst_N74330 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_collidableDestroyableDamageableLayer int64 = jr_aget(jgetf_objectArray(DestroyedEventHandler__uget_list(this)), l_index)
                _ = l_collidableDestroyableDamageableLayer
                if (jexc != 0) {
    break
    }
                jm_onDestroyed_1__hO__xDestroyedEvent(l_collidableDestroyableDamageableLayer, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(DestroyedEventHandler__uget_logUtil(this), jgetf_EXCEPTION(DestroyedEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func DestroyedEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_destroyedEventListenerInterface int64 = l_eventListenerInterface
        _ = l_destroyedEventListenerInterface
        jm_onDestroyed_1__hO__xDestroyedEvent(l_destroyedEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

