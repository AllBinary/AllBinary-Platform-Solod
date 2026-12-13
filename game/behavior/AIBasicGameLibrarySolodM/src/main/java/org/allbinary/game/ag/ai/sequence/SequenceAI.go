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

// jclass SequenceAI extends ArrayAI
// jfield SequenceAI index
var SequenceAI__sinit int64 = 0
var SequenceAI__sv_SEQUENCE_AI int64 = 0
func SequenceAI__sget_SEQUENCE_AI() int64 {
    SequenceAI__clinit()
    return SequenceAI__sv_SEQUENCE_AI
    return 0
}
func SequenceAI__sset_SEQUENCE_AI(v int64) int64 {
    SequenceAI__clinit()
    SequenceAI__sv_SEQUENCE_AI = v
    return v
    return 0
}
func SequenceAI__clinit() int64 {
    if (SequenceAI__sinit != 0) {
        return 0
    }
    SequenceAI__sinit = 1
    ArrayAI__clinit()
    SequenceAI__sv_SEQUENCE_AI = jr_literal(&jls_b7ebf59758a7, "Sequence AI")
    return 0
    return 0
}
func SequenceAI__initFields(this int64) int64 {
    return 0
    return 0
}
func SequenceAI__init_3(this int64, p_artificialIntelligenceInterfaceArray int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_artificialIntelligenceInterfaceArray int64 = p_artificialIntelligenceInterfaceArray
    _ = l_artificialIntelligenceInterfaceArray
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        ArrayAI__init_3(this, l_artificialIntelligenceInterfaceArray, l_ownerLayerInterface, l_gameInput)
        if (jexc != 0) {
    return 0
    }
        SequenceAI__initFields(this)
    return 0
    return 0
}
func SequenceAI__new_3(p_artificialIntelligenceInterfaceArray int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    SequenceAI__clinit()
    var this int64 = jnew(jcid_SequenceAI, jsize_SequenceAI)
    _ = this
    SequenceAI__init_3(this, p_artificialIntelligenceInterfaceArray, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SequenceAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        jm_processAI_1__hO__xAllBinaryLayerManager(jr_aget(jm_getArtificialIntelligenceInterface_0(this), SequenceAI__uget_index(this)), l_allBinaryLayerManager)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SequenceAI__m_next_0(this int64) int64 {
        SequenceAI__uset_index(this, ji(SequenceAI__uget_index(this) + 1))
        var l_artificialIntelligenceInterface int64 = jm_getSelectedArtificialIntelligenceInterface_0(this)
        _ = l_artificialIntelligenceInterface
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getId_0(l_artificialIntelligenceInterface) == ArtificialIntelligence__sget_AI_ID())) {
            var l_artificialIntelligenceTransitionInterface int64 = l_artificialIntelligenceInterface
            _ = l_artificialIntelligenceTransitionInterface
            jm_transition_0(l_artificialIntelligenceTransitionInterface)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func SequenceAI__m_getIndex_0(this int64) int64 {
        return SequenceAI__uget_index(this)
    return 0
    return 0
}
func SequenceAI__m_setIndex_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        SequenceAI__uset_index(this, l_index)
    return 0
    return 0
}
func SequenceAI__m_getSelectedArtificialIntelligenceInterface_0(this int64) int64 {
        return jr_aget(jm_getArtificialIntelligenceInterface_0(this), SequenceAI__uget_index(this))
    return 0
    return 0
}
func SequenceAI__m_getName_0(this int64) int64 {
        return SequenceAI__sget_SEQUENCE_AI()
    return 0
    return 0
}
func SequenceAI__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, ArrayAI__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e007afc570d9, " Selected AI: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), jm_getSelectedArtificialIntelligenceInterface_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_b7ebf59758a7 int64 = 0
var jls_e007afc570d9 int64 = 0

