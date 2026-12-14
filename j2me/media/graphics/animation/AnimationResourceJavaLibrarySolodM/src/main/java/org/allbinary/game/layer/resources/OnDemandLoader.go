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
// jpackage org.allbinary.game.layer.resources

// jclass OnDemandLoader extends Object
// jfield OnDemandLoader onDemandResourcesFactory gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory resourceAnimationInterfaceFactoryInterfaceFactory
var OnDemandLoader__sinit int64 = 0
func OnDemandLoader__clinit() int64 {
    if (OnDemandLoader__sinit != 0) {
        return 0
    }
    OnDemandLoader__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func OnDemandLoader__initFields(this int64) int64 {
    return 0
    return 0
}
func OnDemandLoader__init_3(this int64, p_onDemandResourcesFactory int64, p_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory int64, p_resourceAnimationInterfaceFactoryInterfaceFactory int64) int64 {
    var l_onDemandResourcesFactory int64 = p_onDemandResourcesFactory
    _ = l_onDemandResourcesFactory
    var l_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory int64 = p_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory
    _ = l_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory
    var l_resourceAnimationInterfaceFactoryInterfaceFactory int64 = p_resourceAnimationInterfaceFactoryInterfaceFactory
    _ = l_resourceAnimationInterfaceFactoryInterfaceFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OnDemandLoader__initFields(this)
        OnDemandLoader__uset_onDemandResourcesFactory(this, l_onDemandResourcesFactory)
        OnDemandLoader__uset_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory(this, l_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory)
        OnDemandLoader__uset_resourceAnimationInterfaceFactoryInterfaceFactory(this, l_resourceAnimationInterfaceFactoryInterfaceFactory)
    return 0
    return 0
}
func OnDemandLoader__new_3(p_onDemandResourcesFactory int64, p_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory int64, p_resourceAnimationInterfaceFactoryInterfaceFactory int64) int64 {
    OnDemandLoader__clinit()
    var this int64 = jnew(jcid_OnDemandLoader, jsize_OnDemandLoader)
    _ = this
    OnDemandLoader__init_3(this, p_onDemandResourcesFactory, p_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory, p_resourceAnimationInterfaceFactoryInterfaceFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OnDemandLoader__m_init_3__pOIS__xImageCache_int_String(this int64, p_imageCache int64, p_level int64, p_loadingString int64) int64 {
    var l_imageCache int64 = p_imageCache
    _ = l_imageCache
    var l_level int64 = p_level
    _ = l_level
    var l_loadingString int64 = p_loadingString
    _ = l_loadingString
        var l_resourceLoadingLevelFactory int64 = ResourceLoadingLevelFactory__s_getInstance_0()
        _ = l_resourceLoadingLevelFactory
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(Features__s_getInstance_0(), jgetf_LOAD_ALL(MainFeatureFactory__s_getInstance_0()))) {
            if jt(jm_isInitialized_0(OnDemandLoader__uget_resourceAnimationInterfaceFactoryInterfaceFactory(this))) {
                return 0
            }
            jm_initAll_2__hOS__xImageCache_String(this, l_imageCache, l_loadingString)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_level != jm_getLevel_0(jgetf_LOAD_ALL(l_resourceLoadingLevelFactory)))) {
            var l_layerPlacementInterfaceBasicArrayListFactoryInterface int64 = jm_getInstance_1__hI(OnDemandLoader__uget_gameLayerPlacementInterfaceBasicArrayListFactoryInterfaceFactory(this), l_level)
            _ = l_layerPlacementInterfaceBasicArrayListFactoryInterface
            if (jexc != 0) {
    return 0
    }
            jm_initLevel_4__hOOIS__xLayerPlacementInterfaceBasicArrayListFactoryInterface_ImageCache_int_String(this, l_layerPlacementInterfaceBasicArrayListFactoryInterface, l_imageCache, l_level, l_loadingString)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func OnDemandLoader__m_initAll_2__pOS__xImageCache_String(this int64, p_imageCache int64, p_loadingString int64) int64 {
    var l_imageCache int64 = p_imageCache
    _ = l_imageCache
    var l_loadingString int64 = p_loadingString
    _ = l_loadingString
        var l_index int64 = 0
        _ = l_index
        var l_portion int64 = 120
        _ = l_portion
        var l_onDemandResources int64 = 0
        _ = l_onDemandResources
        {
            var l_onDemandIndex int64 = jm_size_0(OnDemandLoader__uget_onDemandResourcesFactory(this))
        _ = l_onDemandIndex
            var jfirst_N70597 bool = true
_ = jfirst_N70597
            for {
                jfirst_N70597 = false
                if (!jt(jb(jr_predec(&l_onDemandIndex) >= 0))) {
                    break
                }
            l_onDemandResources = jm_remove_1__hI(OnDemandLoader__uget_onDemandResourcesFactory(this), l_onDemandIndex)
            if (jexc != 0) {
    break
    }
            if jt(jb(l_onDemandResources != OnDemandResources__sget_NULL_ON_DEMAND_RESOURCES())) {
                l_index = jm_initAt_5__hOOISI(l_onDemandResources, l_imageCache, OnDemandLoader__uget_resourceAnimationInterfaceFactoryInterfaceFactory(this), l_portion, l_loadingString, l_index)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OnDemandLoader__m_initLevel_4__pOOIS__xLayerPlacementInterfaceBasicArrayListFactoryInterface_ImageCache_int_String(this int64, p_layerPlacementInterfaceBasicArrayListFactoryInterface int64, p_imageCache int64, p_level int64, p_loadingString int64) int64 {
    var l_layerPlacementInterfaceBasicArrayListFactoryInterface int64 = p_layerPlacementInterfaceBasicArrayListFactoryInterface
    _ = l_layerPlacementInterfaceBasicArrayListFactoryInterface
    var l_imageCache int64 = p_imageCache
    _ = l_imageCache
    var l_level int64 = p_level
    _ = l_level
    var l_loadingString int64 = p_loadingString
    _ = l_loadingString
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_portion int64 = 120
        _ = l_portion
        var l_index int64 = 0
        _ = l_index
        var l_onDemandArray int64 = jm_getOnDemandResources_0(l_layerPlacementInterfaceBasicArrayListFactoryInterface)
        _ = l_onDemandArray
        if (jexc != 0) {
    return 0
    }
        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_START(l_commonStrings)), jr_alen(l_onDemandArray))), this, jr_literal(&jls_1da0ec02e1c8, "initLevel"))
        if (jexc != 0) {
    return 0
    }
        var l_onDemandResources int64 = 0
        _ = l_onDemandResources
        {
            var l_onDemandIndex int64 = jr_alen(l_onDemandArray)
        _ = l_onDemandIndex
            var jfirst_N71221 bool = true
_ = jfirst_N71221
            for {
                jfirst_N71221 = false
                if (!jt(jb(jr_predec(&l_onDemandIndex) >= 0))) {
                    break
                }
            l_onDemandResources = jm_remove_1__hI(OnDemandLoader__uget_onDemandResourcesFactory(this), jr_aget(l_onDemandArray, l_onDemandIndex))
            if (jexc != 0) {
    break
    }
            if jt(jb(l_onDemandResources != OnDemandResources__sget_NULL_ON_DEMAND_RESOURCES())) {
                l_index = jm_initAt_5__hOOISI(l_onDemandResources, l_imageCache, OnDemandLoader__uget_resourceAnimationInterfaceFactoryInterfaceFactory(this), l_portion, l_loadingString, l_index)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_1da0ec02e1c8 int64 = 0

