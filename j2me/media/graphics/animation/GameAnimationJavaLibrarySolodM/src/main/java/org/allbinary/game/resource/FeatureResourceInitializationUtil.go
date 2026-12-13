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
// jpackage org.allbinary.game.resource

// jclass FeatureResourceInitializationUtil extends Object
// jfield FeatureResourceInitializationUtil logUtil
var FeatureResourceInitializationUtil__sinit int64 = 0
var FeatureResourceInitializationUtil__sv_instance int64 = 0
func FeatureResourceInitializationUtil__sget_instance() int64 {
    FeatureResourceInitializationUtil__clinit()
    return FeatureResourceInitializationUtil__sv_instance
    return 0
}
func FeatureResourceInitializationUtil__sset_instance(v int64) int64 {
    FeatureResourceInitializationUtil__clinit()
    FeatureResourceInitializationUtil__sv_instance = v
    return v
    return 0
}
func FeatureResourceInitializationUtil__clinit() int64 {
    if (FeatureResourceInitializationUtil__sinit != 0) {
        return 0
    }
    FeatureResourceInitializationUtil__sinit = 1
    Object__clinit()
    FeatureResourceInitializationUtil__sv_instance = FeatureResourceInitializationUtil__new_0()
    return 0
    return 0
}
func FeatureResourceInitializationUtil__initFields(this int64) int64 {
    FeatureResourceInitializationUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FeatureResourceInitializationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FeatureResourceInitializationUtil__initFields(this)
    return 0
}
func FeatureResourceInitializationUtil__new_0() int64 {
    FeatureResourceInitializationUtil__clinit()
    var this int64 = jnew(jcid_FeatureResourceInitializationUtil, jsize_FeatureResourceInitializationUtil)
    _ = this
    FeatureResourceInitializationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FeatureResourceInitializationUtil__s_getInstance_0() int64 {
    FeatureResourceInitializationUtil__clinit()
        return FeatureResourceInitializationUtil__sget_instance()
    return 0
    return 0
}
func FeatureResourceInitializationUtil__m_init_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(FeatureResourceInitializationUtil__uget_logUtil(this), jgetf_START(l_commonStrings), this, jgetf_INIT(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        var l_featuredResourceFactory int64 = FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0()
        _ = l_featuredResourceFactory
        if (jexc != 0) {
    return 0
    }
        jm_init_1__hI(l_featuredResourceFactory, l_level)
        if (jexc != 0) {
    return 0
    }
        jm_init_1__hI(FeaturedResourceRelativeRelationshipFactory__s_getInstance_0(), l_level)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

