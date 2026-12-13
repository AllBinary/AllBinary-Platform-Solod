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

// jclass RandomPatrolAIFactory extends Object implements ArtificialIntelligenceInterfaceFactoryInterface
var RandomPatrolAIFactory__sinit int64 = 0
func RandomPatrolAIFactory__clinit() int64 {
    if (RandomPatrolAIFactory__sinit != 0) {
        return 0
    }
    RandomPatrolAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RandomPatrolAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func RandomPatrolAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RandomPatrolAIFactory__initFields(this)
    return 0
}
func RandomPatrolAIFactory__new_0() int64 {
    RandomPatrolAIFactory__clinit()
    var this int64 = jnew(jcid_RandomPatrolAIFactory, jsize_RandomPatrolAIFactory)
    _ = this
    RandomPatrolAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RandomPatrolAIFactory__m_getInstance_3__pOOO(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        return RandomPatrolAI__new_3(l_hashtable, l_ownerLayerInterface, l_gameInput)
    return 0
    return 0
}

