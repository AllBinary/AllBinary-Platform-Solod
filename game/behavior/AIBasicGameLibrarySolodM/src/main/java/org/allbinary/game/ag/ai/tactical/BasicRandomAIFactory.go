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
// jpackage org.allbinary.game.ag.ai.tactical

// jclass BasicRandomAIFactory extends Object implements ArtificialIntelligenceInterfaceFactoryInterface
var BasicRandomAIFactory__sinit int64 = 0
func BasicRandomAIFactory__clinit() int64 {
    if (BasicRandomAIFactory__sinit != 0) {
        return 0
    }
    BasicRandomAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicRandomAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicRandomAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicRandomAIFactory__initFields(this)
    return 0
}
func BasicRandomAIFactory__new_0() int64 {
    BasicRandomAIFactory__clinit()
    var this int64 = jnew(jcid_BasicRandomAIFactory, jsize_BasicRandomAIFactory)
    _ = this
    BasicRandomAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicRandomAIFactory__m_getInstance_3__pOOO(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        var l_visitor int64 = jm_get_1__hO__xAny(l_hashtable, BasicAI__sget_AI_VISITOR())
        _ = l_visitor
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_visitor == 0)) {
            jthrow(Exception__new_1(jr_literal(&jls_deab251c9020, "No Visitor Provided")))
            if (jexc != 0) {
    return 0
    }
        }
        var l_inputProbability int64 = jm_get_1__hO__xAny(l_hashtable, InputProbability__sget_INPUT_PROBABILITY())
        _ = l_inputProbability
        if (jexc != 0) {
    return 0
    }
        return BasicRandomAI__new_4(l_ownerLayerInterface, l_gameInput, l_inputProbability, l_visitor)
    return 0
    return 0
}
var jls_deab251c9020 int64 = 0

