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
// jpackage org.allbinary.game.ag.ai

// jclass NullAIFactory extends Object implements ArtificialIntelligenceInterfaceFactoryInterface
var NullAIFactory__sinit int64 = 0
var NullAIFactory__sv_NULL_AI int64 = 0
func NullAIFactory__sget_NULL_AI() int64 {
    NullAIFactory__clinit()
    return NullAIFactory__sv_NULL_AI
    return 0
}
func NullAIFactory__sset_NULL_AI(v int64) int64 {
    NullAIFactory__clinit()
    NullAIFactory__sv_NULL_AI = v
    return v
    return 0
}
func NullAIFactory__clinit() int64 {
    if (NullAIFactory__sinit != 0) {
        return 0
    }
    NullAIFactory__sinit = 1
    Object__clinit()
    NullAIFactory__sv_NULL_AI = NullAI__new_0()
    return 0
    return 0
}
func NullAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func NullAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullAIFactory__initFields(this)
    return 0
}
func NullAIFactory__new_0() int64 {
    NullAIFactory__clinit()
    var this int64 = jnew(jcid_NullAIFactory, jsize_NullAIFactory)
    _ = this
    NullAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullAIFactory__m_getInstance_3__pOOO(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        return NullAIFactory__sget_NULL_AI()
    return 0
    return 0
}
func NullAIFactory__s_getInstance_0() int64 {
    NullAIFactory__clinit()
        return NullAIFactory__sget_NULL_AI()
    return 0
    return 0
}

