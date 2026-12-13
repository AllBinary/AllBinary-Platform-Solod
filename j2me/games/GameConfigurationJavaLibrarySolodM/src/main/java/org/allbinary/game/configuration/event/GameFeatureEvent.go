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
// jpackage org.allbinary.game.configuration.event

// jclass GameFeatureEvent extends AllBinaryEventObject
// jfield GameFeatureEvent whatChanged
var GameFeatureEvent__sinit int64 = 0
func GameFeatureEvent__clinit() int64 {
    if (GameFeatureEvent__sinit != 0) {
        return 0
    }
    GameFeatureEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func GameFeatureEvent__initFields(this int64) int64 {
    return 0
    return 0
}
func GameFeatureEvent__init_2(this int64, p_anyType int64, p_whatChanged int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_whatChanged int64 = p_whatChanged
    _ = l_whatChanged
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        GameFeatureEvent__initFields(this)
        GameFeatureEvent__uset_whatChanged(this, l_whatChanged)
    return 0
    return 0
}
func GameFeatureEvent__new_2(p_anyType int64, p_whatChanged int64) int64 {
    GameFeatureEvent__clinit()
    var this int64 = jnew(jcid_GameFeatureEvent, jsize_GameFeatureEvent)
    _ = this
    GameFeatureEvent__init_2(this, p_anyType, p_whatChanged)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameFeatureEvent__m_getWhatChanged_0(this int64) int64 {
        return GameFeatureEvent__uget_whatChanged(this)
    return 0
    return 0
}
func GameFeatureEvent__m_getGameOption_0(this int64) int64 {
        return jm_getSource_0(this)
    return 0
    return 0
}

