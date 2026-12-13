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

// jclass ComboSequenceAI extends SequenceAI
var ComboSequenceAI__sinit int64 = 0
func ComboSequenceAI__clinit() int64 {
    if (ComboSequenceAI__sinit != 0) {
        return 0
    }
    ComboSequenceAI__sinit = 1
    SequenceAI__clinit()
    return 0
    return 0
}
func ComboSequenceAI__initFields(this int64) int64 {
    return 0
    return 0
}
func ComboSequenceAI__init_3(this int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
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
        ComboSequenceAI__initFields(this)
    return 0
    return 0
}
func ComboSequenceAI__new_3(p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    ComboSequenceAI__clinit()
    var this int64 = jnew(jcid_ComboSequenceAI, jsize_ComboSequenceAI)
    _ = this
    ComboSequenceAI__init_3(this, p_artificialIntelligenceInterface, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ComboSequenceAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        var l_artificialIntelligenceInterfaceArray int64 = jm_getArtificialIntelligenceInterface_0(this)
        _ = l_artificialIntelligenceInterfaceArray
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_artificialIntelligenceInterfaceArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70244 bool = true
_ = jfirst_N70244
            for {
                if (!jfirst_N70244) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70244 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_setIndex_1__hI(this, l_index)
            if (jexc != 0) {
    break
    }
            SequenceAI__m_processAI_1__hO__xAllBinaryLayerManager(this, l_allBinaryLayerManager)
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

