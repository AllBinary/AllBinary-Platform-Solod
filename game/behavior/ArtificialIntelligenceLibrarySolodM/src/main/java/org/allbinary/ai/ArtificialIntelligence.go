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
// jpackage org.allbinary.ai

// jclass ArtificialIntelligence extends Object implements ArtificialIntelligenceInterface
var ArtificialIntelligence__sinit int64 = 0
var ArtificialIntelligence__sv_AI_ID int64 = 0
func ArtificialIntelligence__sget_AI_ID() int64 {
    ArtificialIntelligence__clinit()
    return ArtificialIntelligence__sv_AI_ID
    return 0
}
func ArtificialIntelligence__sset_AI_ID(v int64) int64 {
    ArtificialIntelligence__clinit()
    ArtificialIntelligence__sv_AI_ID = v
    return v
    return 0
}
var ArtificialIntelligence__sv_instance int64 = 0
func ArtificialIntelligence__sget_instance() int64 {
    ArtificialIntelligence__clinit()
    return ArtificialIntelligence__sv_instance
    return 0
}
func ArtificialIntelligence__sset_instance(v int64) int64 {
    ArtificialIntelligence__clinit()
    ArtificialIntelligence__sv_instance = v
    return v
    return 0
}
func ArtificialIntelligence__clinit() int64 {
    if (ArtificialIntelligence__sinit != 0) {
        return 0
    }
    ArtificialIntelligence__sinit = 1
    Object__clinit()
    ArtificialIntelligence__sv_AI_ID = 2
    ArtificialIntelligence__sv_instance = ArtificialIntelligence__new_0()
    return 0
    return 0
}
func ArtificialIntelligence__initFields(this int64) int64 {
    return 0
    return 0
}
func ArtificialIntelligence__s_getInstance_0() int64 {
    ArtificialIntelligence__clinit()
        return ArtificialIntelligence__sget_instance()
    return 0
    return 0
}
func ArtificialIntelligence__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ArtificialIntelligence__initFields(this)
    return 0
    return 0
}
func ArtificialIntelligence__new_0() int64 {
    ArtificialIntelligence__clinit()
    var this int64 = jnew(jcid_ArtificialIntelligence, jsize_ArtificialIntelligence)
    _ = this
    ArtificialIntelligence__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ArtificialIntelligence__m_processAI_1__pO(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    return 0
    return 0
}
func ArtificialIntelligence__m_getId_0(this int64) int64 {
        return 1
    return 0
    return 0
}

