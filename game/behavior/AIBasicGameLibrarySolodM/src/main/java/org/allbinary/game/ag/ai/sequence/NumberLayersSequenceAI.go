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

// jclass NumberLayersSequenceAI extends SequenceAI
// jfield NumberLayersSequenceAI numberOfLayersLeft
var NumberLayersSequenceAI__sinit int64 = 0
func NumberLayersSequenceAI__clinit() int64 {
    if (NumberLayersSequenceAI__sinit != 0) {
        return 0
    }
    NumberLayersSequenceAI__sinit = 1
    SequenceAI__clinit()
    return 0
    return 0
}
func NumberLayersSequenceAI__initFields(this int64) int64 {
    return 0
    return 0
}
func NumberLayersSequenceAI__init_4(this int64, p_numberOfEnemiesLeft int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_numberOfEnemiesLeft int64 = p_numberOfEnemiesLeft
    _ = l_numberOfEnemiesLeft
    var l_artificialIntelligenceInterface int64 = p_artificialIntelligenceInterface
    _ = l_artificialIntelligenceInterface
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        SequenceAI__init_3(this, l_artificialIntelligenceInterface, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        NumberLayersSequenceAI__initFields(this)
        NumberLayersSequenceAI__uset_numberOfLayersLeft(this, l_numberOfEnemiesLeft)
    return 0
    return 0
}
func NumberLayersSequenceAI__new_4(p_numberOfEnemiesLeft int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    NumberLayersSequenceAI__clinit()
    var this int64 = jnew(jcid_NumberLayersSequenceAI, jsize_NumberLayersSequenceAI)
    _ = this
    NumberLayersSequenceAI__init_4(this, p_numberOfEnemiesLeft, p_artificialIntelligenceInterface, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NumberLayersSequenceAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        if jt(jb(jm_getIndex_0(this) == 0)) {
            if jt(jb(jm_getSize_0(l_allBinaryLayerManager) < NumberLayersSequenceAI__uget_numberOfLayersLeft(this))) {
                jm_setIndex_1__hI(this, 1)
                if (jexc != 0) {
    return 0
    }
            }
        }
        SequenceAI__m_processAI_1__hO__xAllBinaryLayerManager(this, l_allBinaryLayerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

