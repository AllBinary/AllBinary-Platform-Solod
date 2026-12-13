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
// jpackage org.allbinary.game.ag.ai.scroller

// jclass TerrainPatrolAI extends PacePatrolAI
// jfield TerrainPatrolAI terrainEventListener DOWN CLIFF
var TerrainPatrolAI__sinit int64 = 0
func TerrainPatrolAI__clinit() int64 {
    if (TerrainPatrolAI__sinit != 0) {
        return 0
    }
    TerrainPatrolAI__sinit = 1
    PacePatrolAI__clinit()
    return 0
    return 0
}
func TerrainPatrolAI__initFields(this int64) int64 {
    TerrainPatrolAI__uset_terrainEventListener(this, TerrainEventListener__new_0())
    if (jexc != 0) {
        return 0
    }
    TerrainPatrolAI__uset_DOWN(this, jgetf_DOWN(AngleFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    TerrainPatrolAI__uset_CLIFF(this, BasicTerrainInfo__new_1(TerrainPatrolAI__uget_DOWN(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TerrainPatrolAI__init_3(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        PacePatrolAI__init_3(this, l_hashtable, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        TerrainPatrolAI__initFields(this)
        jm_addListener_1__hO(TerrainEventHandler__s_getInstance_1__hO__xAllBinaryLayer(l_ownerLayerInterface), TerrainPatrolAI__uget_terrainEventListener(this))
        if (jexc != 0) {
    return 0
    }
        jm_onTerrainEvent_1__hU(TerrainPatrolAI__uget_terrainEventListener(this), jm_getNext_1__hO(TerrainEventCircularStaticPool__s_getInstance_0(), TerrainPatrolAI__uget_CLIFF(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainPatrolAI__new_3(p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    TerrainPatrolAI__clinit()
    var this int64 = jnew(jcid_TerrainPatrolAI, jsize_TerrainPatrolAI)
    _ = this
    TerrainPatrolAI__init_3(this, p_hashtable, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TerrainPatrolAI__m_update_0(this int64) int64 {
        PacePatrolAI__m_update_0(this)
        if (jexc != 0) {
    return 0
    }
        jm_changeDirectionIfCliffReached_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TerrainPatrolAI__m_changeDirectionIfCliffReached_0(this int64) int64 {
        var l_list int64 = jm_getList_0(TerrainPatrolAI__uget_terrainEventListener(this))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71651 bool = true
_ = jfirst_N71651
            for {
                if (!jfirst_N71651) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71651 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_terrainEvent int64 = jm_removeAt_1__hI(l_list, l_index)
            _ = l_terrainEvent
            if (jexc != 0) {
    break
    }
            var l_basicTerrainInfo int64 = jm_getBasicTerrainInfo_0(l_terrainEvent)
            _ = l_basicTerrainInfo
            if (jexc != 0) {
    break
    }
            var l_angle int64 = jm_getAngle_0(l_basicTerrainInfo)
            _ = l_angle
            if (jexc != 0) {
    break
    }
            if jt(jb(l_angle == TerrainPatrolAI__uget_DOWN(this))) {
                jm_nextDirection_0(this)
                if (jexc != 0) {
    break
    }
                if jt(jnot(TerrainPatrolAI__uget_isFollowLimitedByTerrain(this))) {
                    jm_putF_3__hSOS(TerrainPatrolAI__uget_logUtil(this), jr_literal(&jls_cd384de4cfaa, "Following Limited"), this, jr_literal(&jls_0e0cba570126, "onTerrainEvent"))
                    if (jexc != 0) {
    break
    }
                    TerrainPatrolAI__uset_isFollowLimitedByTerrain(this, 1)
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_cd384de4cfaa int64 = 0
var jls_0e0cba570126 int64 = 0

