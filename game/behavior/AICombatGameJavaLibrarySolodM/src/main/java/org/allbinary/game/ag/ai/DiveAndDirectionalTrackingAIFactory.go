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

// jclass DiveAndDirectionalTrackingAIFactory extends Object implements ArtificialIntelligenceInterfaceFactoryInterface
var DiveAndDirectionalTrackingAIFactory__sinit int64 = 0
func DiveAndDirectionalTrackingAIFactory__clinit() int64 {
    if (DiveAndDirectionalTrackingAIFactory__sinit != 0) {
        return 0
    }
    DiveAndDirectionalTrackingAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func DiveAndDirectionalTrackingAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func DiveAndDirectionalTrackingAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return DiveAndDirectionalTrackingAIFactory__initFields(this)
    return 0
}
func DiveAndDirectionalTrackingAIFactory__new_0() int64 {
    DiveAndDirectionalTrackingAIFactory__clinit()
    var this int64 = jnew(jcid_DiveAndDirectionalTrackingAIFactory, jsize_DiveAndDirectionalTrackingAIFactory)
    _ = this
    DiveAndDirectionalTrackingAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DiveAndDirectionalTrackingAIFactory__m_getInstance_3__pOOO(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        var l_visitorCanBeNull int64 = jm_get_1__hO__xAny(l_hashtable, BasicAI__sget_AI_VISITOR())
        _ = l_visitorCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_visitorCanBeNull == 0)) {
            l_visitorCanBeNull = ThrustAIVisitorFactory__s_getInstance_0()
            if (jexc != 0) {
    return 0
    }
        }
        var l_hashtable2 int64 = jm_getInstance_0(BasicProbabilityAIDataFactory__new_0())
        _ = l_hashtable2
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hUU(l_hashtable2, BasicAI__sget_AI_VISITOR(), LastKeyAIVisitorFactory__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        var l_artificialIntelligenceInterface int64 = jm_getInstance_3__hOOO__xABHashtable_AllBinaryLayer_GameInput(BasicRandomAIFactory__new_0(), l_hashtable2, l_ownerLayerInterface, l_gameInput)
        _ = l_artificialIntelligenceInterface
        if (jexc != 0) {
    return 0
    }
        return DiveAndDirectionalTrackingAI__new_4(l_ownerLayerInterface, l_artificialIntelligenceInterface, l_gameInput, l_visitorCanBeNull)
    return 0
    return 0
}

