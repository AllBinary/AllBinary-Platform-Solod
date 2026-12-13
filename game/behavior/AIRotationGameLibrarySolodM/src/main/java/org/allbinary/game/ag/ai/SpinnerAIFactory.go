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

// jclass SpinnerAIFactory extends Object implements ArtificialIntelligenceInterfaceFactoryInterface
var SpinnerAIFactory__sinit int64 = 0
func SpinnerAIFactory__clinit() int64 {
    if (SpinnerAIFactory__sinit != 0) {
        return 0
    }
    SpinnerAIFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func SpinnerAIFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SpinnerAIFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SpinnerAIFactory__initFields(this)
    return 0
}
func SpinnerAIFactory__new_0() int64 {
    SpinnerAIFactory__clinit()
    var this int64 = jnew(jcid_SpinnerAIFactory, jsize_SpinnerAIFactory)
    _ = this
    SpinnerAIFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpinnerAIFactory__m_getInstance_3__pOOO(this int64, p_hashtable int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
        var l_direction int64 = jr_aput(jr_newArray(1), 0, Canvas__sget_LEFT())
        _ = l_direction
        return SpinnerAI__new_3(l_direction, l_ownerLayerInterface, l_gameInput)
    return 0
    return 0
}

