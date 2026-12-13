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
// jpackage org.allbinary.game.terrain

// jclass TerrainEventHandler extends BasicEventHandler
// jfield TerrainEventHandler list
var TerrainEventHandler__sinit int64 = 0
var TerrainEventHandler__sv_hashtable int64 = 0
func TerrainEventHandler__sget_hashtable() int64 {
    TerrainEventHandler__clinit()
    return TerrainEventHandler__sv_hashtable
    return 0
}
func TerrainEventHandler__sset_hashtable(v int64) int64 {
    TerrainEventHandler__clinit()
    TerrainEventHandler__sv_hashtable = v
    return v
    return 0
}
func TerrainEventHandler__clinit() int64 {
    if (TerrainEventHandler__sinit != 0) {
        return 0
    }
    TerrainEventHandler__sinit = 1
    BasicEventHandler__clinit()
    TerrainEventHandler__sv_hashtable = jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func TerrainEventHandler__initFields(this int64) int64 {
    TerrainEventHandler__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TerrainEventHandler__s_init_0() int64 {
    TerrainEventHandler__clinit()
        TerrainEventHandler__sset_hashtable(jm_createHashtable_0(StdUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainEventHandler__s_getInstance_1__pO(p_anyType int64) int64 {
    TerrainEventHandler__clinit()
    var l_anyType int64 = p_anyType
    _ = l_anyType
        var l_eventHandlerCanBeNull int64 = jm_get_1__hO__xAny(TerrainEventHandler__sget_hashtable(), l_anyType)
        _ = l_eventHandlerCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_eventHandlerCanBeNull == 0)) {
            l_eventHandlerCanBeNull = TerrainEventHandler__new_0()
            if (jexc != 0) {
    return 0
    }
            jm_put_2__hOO__xAny_Any(TerrainEventHandler__sget_hashtable(), l_anyType, l_eventHandlerCanBeNull)
            if (jexc != 0) {
    return 0
    }
        }
        return l_eventHandlerCanBeNull
    return 0
    return 0
}
func TerrainEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TerrainEventHandler__initFields(this)
    return 0
    return 0
}
func TerrainEventHandler__new_0() int64 {
    TerrainEventHandler__clinit()
    var this int64 = jnew(jcid_TerrainEventHandler, jsize_TerrainEventHandler)
    _ = this
    TerrainEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TerrainEventHandler__m_addListener_1__pO(this int64, p_terrainEventListener int64) int64 {
    var l_terrainEventListener int64 = p_terrainEventListener
    _ = l_terrainEventListener
        if jt(jnot(jm_contains_1__hO__xTerrainEventListener(TerrainEventHandler__uget_list(this), l_terrainEventListener))) {
            jm_add_1__hO__xTerrainEventListener(TerrainEventHandler__uget_list(this), l_terrainEventListener)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func TerrainEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_clear_0(TerrainEventHandler__uget_list(this))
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
func TerrainEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_remove_1__hO__xEventListenerInterface(TerrainEventHandler__uget_list(this), l_eventListenerInterface)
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
func TerrainEventHandler__m_fireEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        {
            var l_index int64 = jm_size_0(TerrainEventHandler__uget_list(this))
        _ = l_index
            var jfirst_N69463 bool = true
_ = jfirst_N69463
            for {
                jfirst_N69463 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            for {
                var l_terrainEventListener int64 = jm_get_1__hI(TerrainEventHandler__uget_list(this), l_index)
                _ = l_terrainEventListener
                if (jexc != 0) {
    break
    }
                jm_onTerrainEvent_1__hO__xTerrainEvent(l_terrainEventListener, l_eventObject)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(TerrainEventHandler__uget_logUtil(this), jgetf_EXCEPTION(TerrainEventHandler__uget_commonStrings(this)), this, jgetf_FIRE_EVENT(EventStrings__s_getInstance_0()), l_e)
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
func TerrainEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_terrainEventListenerInterface int64 = l_eventListenerInterface
        _ = l_terrainEventListenerInterface
        jm_onTerrainEvent_1__hO__xTerrainEvent(l_terrainEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

