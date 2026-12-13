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

// jclass GameInitializedEvent extends AllBinaryEventObject
// jfield GameInitializedEvent resourceLoadingLevel level
var GameInitializedEvent__sinit int64 = 0
func GameInitializedEvent__clinit() int64 {
    if (GameInitializedEvent__sinit != 0) {
        return 0
    }
    GameInitializedEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func GameInitializedEvent__initFields(this int64) int64 {
    GameInitializedEvent__uset_resourceLoadingLevel(this, jgetf_LEVEL(ResourceLoadingLevelFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInitializedEvent__init_1(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        GameInitializedEvent__initFields(this)
    return 0
    return 0
}
func GameInitializedEvent__new_1(p_anyType int64) int64 {
    GameInitializedEvent__clinit()
    var this int64 = jnew(jcid_GameInitializedEvent, jsize_GameInitializedEvent)
    _ = this
    GameInitializedEvent__init_1(this, p_anyType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInitializedEvent__m_setLevel_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        GameInitializedEvent__uset_level(this, l_level)
        GameInitializedEvent__uset_resourceLoadingLevel(this, jgetf_LEVEL(ResourceLoadingLevelFactory__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInitializedEvent__m_getLevel_0(this int64) int64 {
        return GameInitializedEvent__uget_level(this)
    return 0
    return 0
}
func GameInitializedEvent__m_setResourceLoadingLevel_1__pO(this int64, p_resourceLoadingLevel int64) int64 {
    var l_resourceLoadingLevel int64 = p_resourceLoadingLevel
    _ = l_resourceLoadingLevel
        GameInitializedEvent__uset_resourceLoadingLevel(this, l_resourceLoadingLevel)
        GameInitializedEvent__uset_level(this, jm_getLevel_0(GameInitializedEvent__uget_resourceLoadingLevel(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInitializedEvent__m_getResourceLoadingLevel_0(this int64) int64 {
        return GameInitializedEvent__uget_resourceLoadingLevel(this)
    return 0
    return 0
}

