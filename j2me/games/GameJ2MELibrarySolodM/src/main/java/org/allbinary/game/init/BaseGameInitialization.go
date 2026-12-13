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

// jclass BaseGameInitialization extends Object implements GameInitializationInterface
// jfield BaseGameInitialization resourceInitializationArray portion initialized EARLY_RESOURCES GAME_RESOURCES EARLY_CHANGABLE_RESOURCES GAME_CHANGABLE_RESOURCES gameInitialized allLoaded
var BaseGameInitialization__sinit int64 = 0
var BaseGameInitialization__sv_NULL_BASE_GAME_INITIALIZATION int64 = 0
func BaseGameInitialization__sget_NULL_BASE_GAME_INITIALIZATION() int64 {
    BaseGameInitialization__clinit()
    return BaseGameInitialization__sv_NULL_BASE_GAME_INITIALIZATION
    return 0
}
func BaseGameInitialization__sset_NULL_BASE_GAME_INITIALIZATION(v int64) int64 {
    BaseGameInitialization__clinit()
    BaseGameInitialization__sv_NULL_BASE_GAME_INITIALIZATION = v
    return v
    return 0
}
func BaseGameInitialization__clinit() int64 {
    if (BaseGameInitialization__sinit != 0) {
        return 0
    }
    BaseGameInitialization__sinit = 1
    Object__clinit()
    BaseGameInitialization__sv_NULL_BASE_GAME_INITIALIZATION = BaseGameInitialization__new_2(jr_newArray(0), 0)
    return 0
    return 0
}
func BaseGameInitialization__initFields(this int64) int64 {
    BaseGameInitialization__uset_EARLY_RESOURCES(this, 0)
    if (jexc != 0) {
        return 0
    }
    BaseGameInitialization__uset_GAME_RESOURCES(this, 1)
    if (jexc != 0) {
        return 0
    }
    BaseGameInitialization__uset_EARLY_CHANGABLE_RESOURCES(this, 2)
    if (jexc != 0) {
        return 0
    }
    BaseGameInitialization__uset_GAME_CHANGABLE_RESOURCES(this, 3)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseGameInitialization__init_2(this int64, p_resourceInitializationArray int64, p_portion int64) int64 {
    var l_resourceInitializationArray int64 = p_resourceInitializationArray
    _ = l_resourceInitializationArray
    var l_portion int64 = p_portion
    _ = l_portion
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BaseGameInitialization__initFields(this)
        BaseGameInitialization__uset_resourceInitializationArray(this, l_resourceInitializationArray)
        BaseGameInitialization__uset_portion(this, l_portion)
    return 0
    return 0
}
func BaseGameInitialization__new_2(p_resourceInitializationArray int64, p_portion int64) int64 {
    BaseGameInitialization__clinit()
    var this int64 = jnew(jcid_BaseGameInitialization, jsize_BaseGameInitialization)
    _ = this
    BaseGameInitialization__init_2(this, p_resourceInitializationArray, p_portion)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseGameInitialization__m_initKey_1__pI(this int64, p_portion int64) int64 {
    var l_portion int64 = p_portion
    _ = l_portion
    return 0
    return 0
}
func BaseGameInitialization__m_initKeyMapping_2__pOI(this int64, p_abeClientInformation int64, p_portion int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_portion int64 = p_portion
    _ = l_portion
        if jt(jm_isChangedFeature_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_INPUT_MAPPING(InputFeatureFactory__s_getInstance_0()))) {
            jm_init_1__hO__xAbeClientInformationInterface(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0()), l_abeClientInformation)
            if (jexc != 0) {
    return 0
    }
            jm_addNormalPortion_2__hIS(ProgressCanvasFactory__s_getInstance_0(), 50, jr_literal(&jls_05fa9850f349, "Game Keys"))
            if (jexc != 0) {
    return 0
    }
            jm_remove_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_INPUT_MAPPING(InputFeatureFactory__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseGameInitialization__m_init_3__pOOI(this int64, p_abeClientInformation int64, p_commandListener int64, p_level int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_commandListener int64 = p_commandListener
    _ = l_commandListener
    var l_level int64 = p_level
    _ = l_level
        var l_resourceLoadingLevelFactory int64 = ResourceLoadingLevelFactory__s_getInstance_0()
        _ = l_resourceLoadingLevelFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jnot(jm_isInitialized_0(this))) && jt((jb(jt(jb(l_level == jm_getLevel_0(jgetf_LOAD_ALL(l_resourceLoadingLevelFactory)))) || jt(jb(l_level == jm_getLevel_0(jgetf_LOAD_EARLY(l_resourceLoadingLevelFactory))))))))) {
            var l_localPortion int64 = 40
            _ = l_localPortion
            if jt(jb(l_level == jm_getLevel_0(jgetf_LOAD_EARLY(l_resourceLoadingLevelFactory)))) {
                l_localPortion = 8
            }
            jm_setInitialized_1__hZ(this, 1)
            if (jexc != 0) {
    return 0
    }
            jm_initKey_1__hI(this, jm_getPortion_0(this))
            if (jexc != 0) {
    return 0
    }
            jm_initKeyMapping_2__hOI__xAbeClientInformationInterface_int(this, l_abeClientInformation, jm_getPortion_0(this))
            if (jexc != 0) {
    return 0
    }
            jm_init_0(GameKeyEventFactory__s_getInstance_0())
            if (jexc != 0) {
    return 0
    }
            var l_progressCanvas int64 = ProgressCanvasFactory__s_getInstance_0()
            _ = l_progressCanvas
            if (jexc != 0) {
    return 0
    }
            jm_addNormalPortion_2__hIS(l_progressCanvas, l_localPortion, jr_literal(&jls_f3bb83797194, "Game Key Events"))
            if (jexc != 0) {
    return 0
    }
            jm_init_1__hU(BasicTouchInputFactory__s_getInstance_0(), jm_getInputMapping_0(jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
            CancelTouchButtonInputFactory__s_getInstance_0()
            if (jexc != 0) {
    return 0
    }
            jm_addNormalPortion_2__hIS(l_progressCanvas, l_localPortion, jr_literal(&jls_f93186795033, "Touch Input"))
            if (jexc != 0) {
    return 0
    }
            jm_init_0(CompleteMotionGestureInputToGameMotionGestureInput__s_getInstance_0())
            if (jexc != 0) {
    return 0
    }
            jm_addNormalPortion_2__hIS(l_progressCanvas, l_localPortion, jr_literal(&jls_cefed7f7273b, "Motion Input"))
            if (jexc != 0) {
    return 0
    }
            GameFeatureImageCacheFactory__s_init_0()
            if (jexc != 0) {
    return 0
    }
            jm_addNormalPortion_2__hIS(l_progressCanvas, l_localPortion, jr_literal(&jls_5401f913a061, "Image Cache"))
            if (jexc != 0) {
    return 0
    }
            jm_init_0(jr_aget(BaseGameInitialization__uget_resourceInitializationArray(this), BaseGameInitialization__uget_EARLY_RESOURCES(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseGameInitialization__m_resourceInitialization_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        var l_resourceLoadingLevelFactory int64 = ResourceLoadingLevelFactory__s_getInstance_0()
        _ = l_resourceLoadingLevelFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jm_resourceAnimationChange_0(this)) && jt(jb(l_level == jm_getLevel_0(jgetf_LOAD_EARLY(l_resourceLoadingLevelFactory)))))) {
            jm_clearResources_0(this)
            if (jexc != 0) {
    return 0
    }
            jm_init_0(jr_aget(BaseGameInitialization__uget_resourceInitializationArray(this), BaseGameInitialization__uget_EARLY_CHANGABLE_RESOURCES(this)))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jt(jm_resourceAnimationChange_0(this)) && jt(jb(l_level == jm_getLevel_0(jgetf_LOAD_ALL(l_resourceLoadingLevelFactory)))))) {
            if jt(BaseGameInitialization__uget_allLoaded(this)) {
                jm_clearResources_0(this)
                if (jexc != 0) {
    return 0
    }
            }
            if jt(jb(jm_size_0(jm_getList_0(FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0())) == 0)) {
                jm_init_0(jr_aget(BaseGameInitialization__uget_resourceInitializationArray(this), BaseGameInitialization__uget_EARLY_CHANGABLE_RESOURCES(this)))
                if (jexc != 0) {
    return 0
    }
            }
            jm_init_0(jr_aget(BaseGameInitialization__uget_resourceInitializationArray(this), BaseGameInitialization__uget_GAME_CHANGABLE_RESOURCES(this)))
            if (jexc != 0) {
    return 0
    }
            BaseGameInitialization__uset_allLoaded(this, 1)
        }
    return 0
    return 0
}
func BaseGameInitialization__m_resourceAnimationChange_0(this int64) int64 {
        var l_changedGameFeatureListener int64 = ChangedGameFeatureListener__s_getInstance_0()
        _ = l_changedGameFeatureListener
        if (jexc != 0) {
    return 0
    }
        var l_gameConfigurationCentral int64 = GameConfigurationCentral__s_getInstance_0()
        _ = l_gameConfigurationCentral
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isChangedGameConfiguration_1__hU(l_changedGameFeatureListener, jgetf_SCALE(l_gameConfigurationCentral))) {
            return 1
        }
        if jt(jm_isChangedFeature_1__hU(ChangedGameFeatureListener__s_getInstance_0(), jgetf_STATIC(MainFeatureFactory__s_getInstance_0()))) {
            return 1
        }
        return 0
    return 0
    return 0
}
func BaseGameInitialization__m_clearResources_0(this int64) int64 {
        BaseGameInitialization__uset_allLoaded(this, 0)
        GameFeatureImageCacheFactory__s_releaseAll_0()
        if (jexc != 0) {
    return 0
    }
        var l_featuredAnimationInterfaceFactoryInterfaceFactory int64 = FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0()
        _ = l_featuredAnimationInterfaceFactoryInterfaceFactory
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(l_featuredAnimationInterfaceFactoryInterfaceFactory)
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(FeaturedResourceRelativeRelationshipFactory__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameInitialization__m_setGameInitialized_1__pZ(this int64, p_gameInitialized int64) int64 {
    var l_gameInitialized int64 = p_gameInitialized
    _ = l_gameInitialized
        BaseGameInitialization__uset_gameInitialized(this, l_gameInitialized)
    return 0
    return 0
}
func BaseGameInitialization__m_isGameInitialized_0(this int64) int64 {
        return BaseGameInitialization__uget_gameInitialized(this)
    return 0
    return 0
}
func BaseGameInitialization__m_getPortion_0(this int64) int64 {
        return BaseGameInitialization__uget_portion(this)
    return 0
    return 0
}
func BaseGameInitialization__m_setInitialized_1__pZ(this int64, p_initialized int64) int64 {
    var l_initialized int64 = p_initialized
    _ = l_initialized
        BaseGameInitialization__uset_initialized(this, l_initialized)
    return 0
    return 0
}
func BaseGameInitialization__m_isInitialized_0(this int64) int64 {
        return BaseGameInitialization__uget_initialized(this)
    return 0
    return 0
}
var jls_05fa9850f349 int64 = 0
var jls_f3bb83797194 int64 = 0
var jls_f93186795033 int64 = 0
var jls_cefed7f7273b int64 = 0
var jls_5401f913a061 int64 = 0

