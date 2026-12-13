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

// jclass ArrayAI extends BasicAI
// jfield ArrayAI artificialIntelligenceInterfaceArray
var ArrayAI__sinit int64 = 0
func ArrayAI__clinit() int64 {
    if (ArrayAI__sinit != 0) {
        return 0
    }
    ArrayAI__sinit = 1
    BasicAI__clinit()
    return 0
    return 0
}
func ArrayAI__initFields(this int64) int64 {
    return 0
    return 0
}
func ArrayAI__init_3(this int64, p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_artificialIntelligenceInterface int64 = p_artificialIntelligenceInterface
    _ = l_artificialIntelligenceInterface
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        BasicAI__init_2(this, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        ArrayAI__initFields(this)
        ArrayAI__uset_artificialIntelligenceInterfaceArray(this, l_artificialIntelligenceInterface)
    return 0
    return 0
}
func ArrayAI__new_3(p_artificialIntelligenceInterface int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    ArrayAI__clinit()
    var this int64 = jnew(jcid_ArrayAI, jsize_ArrayAI)
    _ = this
    ArrayAI__init_3(this, p_artificialIntelligenceInterface, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ArrayAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        var l_size int64 = jr_alen(ArrayAI__uget_artificialIntelligenceInterfaceArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70209 bool = true
_ = jfirst_N70209
            for {
                if (!jfirst_N70209) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70209 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_processAI_1__hO__xAllBinaryLayerManager(jr_aget(ArrayAI__uget_artificialIntelligenceInterfaceArray(this), l_index), l_allBinaryLayerManager)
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
func ArrayAI__m_getArtificialIntelligenceInterface_0(this int64) int64 {
        return ArrayAI__uget_artificialIntelligenceInterfaceArray(this)
    return 0
    return 0
}

