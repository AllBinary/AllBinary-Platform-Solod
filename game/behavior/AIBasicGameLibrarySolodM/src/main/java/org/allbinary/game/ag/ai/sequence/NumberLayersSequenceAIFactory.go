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
// jpackage org.allbinary.game.ag.ai.sequence

// jclass NumberLayersSequenceAIFactory extends Object
var NumberLayersSequenceAIFactory__sinit int64 = 0
func NumberLayersSequenceAIFactory__clinit() int64 {
    if (NumberLayersSequenceAIFactory__sinit != 0) {
        return 0
    }
    NumberLayersSequenceAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func NumberLayersSequenceAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func NumberLayersSequenceAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NumberLayersSequenceAIFactory__initFields(this)
    return 0
}
func NumberLayersSequenceAIFactory__new_0() int64 {
    NumberLayersSequenceAIFactory__clinit()
    var this int64 = jnew(jcid_NumberLayersSequenceAIFactory, jsize_NumberLayersSequenceAIFactory)
    _ = this
    NumberLayersSequenceAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NumberLayersSequenceAIFactory__m_getInstance_4__pIAOO(this int64, p_numberOfEnemiesLeft int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_numberOfEnemiesLeft int64 = p_numberOfEnemiesLeft
    _ = l_numberOfEnemiesLeft
    var l_artificialIntelligenceInterface int64 = p_artificialIntelligenceInterface
    _ = l_artificialIntelligenceInterface
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        return NumberLayersSequenceAI__new_4(l_numberOfEnemiesLeft, l_artificialIntelligenceInterface, l_ownerLayerInterface, l_gameInput)
    return 0
    return 0
}

