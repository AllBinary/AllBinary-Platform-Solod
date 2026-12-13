// Generated Code Do Not Modify
// jpackage org.allbinary.game.terrain

// jclass TerrainEventListener extends Object implements TerrainEventListenerInterface
// jfield TerrainEventListener list
var TerrainEventListener__sinit int64 = 0
func TerrainEventListener__clinit() int64 {
    if (TerrainEventListener__sinit != 0) {
        return 0
    }
    TerrainEventListener__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TerrainEventListener__initFields(this int64) int64 {
    TerrainEventListener__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TerrainEventListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TerrainEventListener__initFields(this)
    return 0
}
func TerrainEventListener__new_0() int64 {
    TerrainEventListener__clinit()
    var this int64 = jnew(jcid_TerrainEventListener, jsize_TerrainEventListener)
    _ = this
    TerrainEventListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TerrainEventListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainEventListener__m_onTerrainEvent_1__pO(this int64, p_terrainEvent int64) int64 {
    var l_terrainEvent int64 = p_terrainEvent
    _ = l_terrainEvent
        jm_clear_0(TerrainEventListener__uget_list(this))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xTerrainEvent(TerrainEventListener__uget_list(this), l_terrainEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainEventListener__m_getList_0(this int64) int64 {
        return TerrainEventListener__uget_list(this)
    return 0
    return 0
}

