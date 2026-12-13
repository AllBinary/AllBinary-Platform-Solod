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
// jpackage org.allbinary.game.init

// jclass GameInitializationUtil extends Object
// jfield GameInitializationUtil EVENT
var GameInitializationUtil__sinit int64 = 0
var GameInitializationUtil__sv_instance int64 = 0
func GameInitializationUtil__sget_instance() int64 {
    GameInitializationUtil__clinit()
    return GameInitializationUtil__sv_instance
    return 0
}
func GameInitializationUtil__sset_instance(v int64) int64 {
    GameInitializationUtil__clinit()
    GameInitializationUtil__sv_instance = v
    return v
    return 0
}
func GameInitializationUtil__clinit() int64 {
    if (GameInitializationUtil__sinit != 0) {
        return 0
    }
    GameInitializationUtil__sinit = 1
    Object__clinit()
    GameInitializationUtil__sv_instance = GameInitializationUtil__new_0()
    return 0
    return 0
}
func GameInitializationUtil__initFields(this int64) int64 {
    GameInitializationUtil__uset_EVENT(this, GameInitializedEvent__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInitializationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameInitializationUtil__initFields(this)
    return 0
}
func GameInitializationUtil__new_0() int64 {
    GameInitializationUtil__clinit()
    var this int64 = jnew(jcid_GameInitializationUtil, jsize_GameInitializationUtil)
    _ = this
    GameInitializationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInitializationUtil__m_initDemo_3__pOOO(this int64, p_abeClientInformation int64, p_canvas int64, p_gameInitializationInterfaceFactoryInterface int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_gameInitializationInterfaceFactoryInterface int64 = p_gameInitializationInterfaceFactoryInterface
    _ = l_gameInitializationInterfaceFactoryInterface
        var l_mainFeatureFactory int64 = MainFeatureFactory__s_getInstance_0()
        _ = l_mainFeatureFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isChangedFeature_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_STATIC(l_mainFeatureFactory))) {
            var l_gameInitializationInterface int64 = jm_getInstance_0(l_gameInitializationInterfaceFactoryInterface)
            _ = l_gameInitializationInterface
            if (jexc != 0) {
    return 0
    }
            var l_features int64 = Features__s_getInstance_0()
            _ = l_features
            if (jexc != 0) {
    return 0
    }
            if jt(jm_isFeature_1__hU(l_features, jgetf_LOAD_ALL(l_mainFeatureFactory))) {
                jm_initGame_3__hOOO__xAbeClientInformationInterface_MyCanvas_BasicBuildGameInitializerFactory(this, l_abeClientInformation, l_canvas, l_gameInitializationInterfaceFactoryInterface)
                if (jexc != 0) {
    return 0
    }
            } else if jt(jm_isFeature_1__hU(l_features, jgetf_LOAD_ONDEMAND(l_mainFeatureFactory))) {
                var l_resourceLoadingLevelFactory int64 = ResourceLoadingLevelFactory__s_getInstance_0()
                _ = l_resourceLoadingLevelFactory
                if (jexc != 0) {
    return 0
    }
                jm_init_3__hOUI(l_gameInitializationInterface, l_abeClientInformation, jm_getCustomCommandListener_0(l_canvas), jm_getLevel_0(jgetf_LOAD_EARLY(l_resourceLoadingLevelFactory)))
                if (jexc != 0) {
    return 0
    }
                jm_setResourceLoadingLevel_1__hU(GameInitializationUtil__uget_EVENT(this), jgetf_LOAD_EARLY(l_resourceLoadingLevelFactory))
                if (jexc != 0) {
    return 0
    }
            } else {
                jthrow(Exception__new_1(jr_literal(&jls_906f3ca02f55, "No Loading Feature Available")))
                if (jexc != 0) {
    return 0
    }
            }
            jm_fireEvent_1__hO(GameInitializedEventHandler__s_getInstance_0(), GameInitializationUtil__uget_EVENT(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInitializationUtil__m_initGame_3__pOOO(this int64, p_abeClientInformation int64, p_canvas int64, p_gameInitializationInterfaceFactoryInterface int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_gameInitializationInterfaceFactoryInterface int64 = p_gameInitializationInterfaceFactoryInterface
    _ = l_gameInitializationInterfaceFactoryInterface
        if jt(jm_isChangedFeature_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_STATIC(MainFeatureFactory__s_getInstance_0()))) {
            var l_gameInitializationInterface int64 = jm_getInstance_0(l_gameInitializationInterfaceFactoryInterface)
            _ = l_gameInitializationInterface
            if (jexc != 0) {
    return 0
    }
            var l_resourceLoadingLevelFactory int64 = ResourceLoadingLevelFactory__s_getInstance_0()
            _ = l_resourceLoadingLevelFactory
            if (jexc != 0) {
    return 0
    }
            jm_init_3__hOUI(l_gameInitializationInterface, l_abeClientInformation, jm_getCustomCommandListener_0(l_canvas), jm_getLevel_0(jgetf_LOAD_ALL(l_resourceLoadingLevelFactory)))
            if (jexc != 0) {
    return 0
    }
            jm_setResourceLoadingLevel_1__hU(GameInitializationUtil__uget_EVENT(this), jgetf_LOAD_ALL(l_resourceLoadingLevelFactory))
            if (jexc != 0) {
    return 0
    }
            jm_fireEvent_1__hO(GameInitializedEventHandler__s_getInstance_0(), GameInitializationUtil__uget_EVENT(this))
            if (jexc != 0) {
    return 0
    }
            jm_remove_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_STATIC(MainFeatureFactory__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameInitializationUtil__s_getInstance_0() int64 {
    GameInitializationUtil__clinit()
        return GameInitializationUtil__sget_instance()
    return 0
    return 0
}
var jls_906f3ca02f55 int64 = 0

