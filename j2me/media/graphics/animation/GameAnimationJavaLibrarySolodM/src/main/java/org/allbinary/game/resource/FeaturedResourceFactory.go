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

// jclass FeaturedResourceFactory extends Object
// jfield FeaturedResourceFactory logUtil list commonStrings ANIMATION_FEATURES IMAGE_LABEL IMAGE_GRAPHICS_ARRAY IMAGE_GRAPHICS_ROTATION SPRITE_QUARTER SPRITE_FULL IS_LOADING_LEVEL_LABEL IS_FEATURE GAME_FEATURE_CONTROLLED
var FeaturedResourceFactory__sinit int64 = 0
func FeaturedResourceFactory__clinit() int64 {
    if (FeaturedResourceFactory__sinit != 0) {
        return 0
    }
    FeaturedResourceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func FeaturedResourceFactory__initFields(this int64) int64 {
    FeaturedResourceFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_ANIMATION_FEATURES(this, jr_literal(&jls_c23592a08390, "Animation Features: Vector: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_IMAGE_LABEL(this, jr_literal(&jls_0283e8b1c99b, " Image: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_IMAGE_GRAPHICS_ARRAY(this, jr_literal(&jls_a9d4104bec63, "Image Array: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_IMAGE_GRAPHICS_ROTATION(this, jr_literal(&jls_0812e439d5fd, "Image Rotate: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_SPRITE_QUARTER(this, jr_literal(&jls_85a6612ab890, " Sprite Quarter: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_SPRITE_FULL(this, jr_literal(&jls_13ed343c8f2e, " Sprite Full: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_IS_LOADING_LEVEL_LABEL(this, jr_literal(&jls_8fd3e12f029d, " isLoadingLevel "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_IS_FEATURE(this, jr_literal(&jls_65e2db700463, " isFeature: "))
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__uset_GAME_FEATURE_CONTROLLED(this, jr_literal(&jls_3c4f581a4f6e, "GameFeatureControlledInterface: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FeaturedResourceFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FeaturedResourceFactory__initFields(this)
    return 0
    return 0
}
func FeaturedResourceFactory__new_0() int64 {
    FeaturedResourceFactory__clinit()
    var this int64 = jnew(jcid_FeaturedResourceFactory, jsize_FeaturedResourceFactory)
    _ = this
    FeaturedResourceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FeaturedResourceFactory__m_init_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        var l_size int64 = jm_size_0(FeaturedResourceFactory__uget_list(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68986 bool = true
_ = jfirst_N68986
            for {
                if (!jfirst_N68986) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68986 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_featureInterface int64 = jr_aget(jgetf_objectArray(FeaturedResourceFactory__uget_list(this)), l_index)
            _ = l_featureInterface
            if (jexc != 0) {
    break
    }
            var l_isLoadingLevel int64 = jm_isLoadingLevel_1__hI(l_featureInterface, l_level)
            _ = l_isLoadingLevel
            if (jexc != 0) {
    break
    }
            var l_isFeature int64 = jm_isFeature_0(l_featureInterface)
            _ = l_isFeature
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(FeaturedResourceFactory__uget_logUtil(this), jm_toString_0(jm_appendboolean_1__hZ(jm_append_1__hS(jm_appendboolean_1__hZ(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), FeaturedResourceFactory__uget_GAME_FEATURE_CONTROLLED(this)), jm_toString_0(l_featureInterface)), FeaturedResourceFactory__uget_IS_LOADING_LEVEL_LABEL(this)), jm_getLevelString_1__hI(ResourceLoadingLevelFactory__s_getInstance_0(), l_level)), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())), l_isLoadingLevel), FeaturedResourceFactory__uget_IS_FEATURE(this)), l_isFeature)), this, jgetf_INIT(FeaturedResourceFactory__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(l_isLoadingLevel) && jt(l_isFeature))) {
                jm_init_1__hI(l_featureInterface, l_level)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_graphicsFeatureFactory int64 = GraphicsFeatureFactory__s_getInstance_0()
        _ = l_graphicsFeatureFactory
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_ANIMATION_FEATURES(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_VECTOR_GRAPHICS(l_graphicsFeatureFactory)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_IMAGE_LABEL(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_IMAGE_GRAPHICS(l_graphicsFeatureFactory)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(FeaturedResourceFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_INIT(FeaturedResourceFactory__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(l_features, jgetf_IMAGE_GRAPHICS(l_graphicsFeatureFactory))) {
            jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_IMAGE_GRAPHICS_ARRAY(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_IMAGE_TO_ARRAY_GRAPHICS(l_graphicsFeatureFactory)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_IMAGE_GRAPHICS_ROTATION(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_IMAGE_TO_ARRAY_GRAPHICS(l_graphicsFeatureFactory)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_SPRITE_QUARTER(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_SPRITE_QUARTER_ROTATION_GRAPHICS(l_graphicsFeatureFactory)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, FeaturedResourceFactory__uget_SPRITE_FULL(this))
            if (jexc != 0) {
    return 0
    }
            jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hU(l_features, jgetf_SPRITE_FULL_GRAPHICS(l_graphicsFeatureFactory)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(FeaturedResourceFactory__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_INIT(FeaturedResourceFactory__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func FeaturedResourceFactory__m_clear_0(this int64) int64 {
        jm_clear_0(FeaturedResourceFactory__uget_list(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func FeaturedResourceFactory__m_add_1__pO(this int64, p_featureInterface int64) int64 {
    var l_featureInterface int64 = p_featureInterface
    _ = l_featureInterface
        jm_putF_3__hSOS(FeaturedResourceFactory__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_toString_1__hO__xGameFeatureControlledInterface(StringUtil__s_getInstance_0(), l_featureInterface))), this, jgetf_ADD(FeaturedResourceFactory__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO__xGameFeatureControlledInterface(FeaturedResourceFactory__uget_list(this), l_featureInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func FeaturedResourceFactory__m_getList_0(this int64) int64 {
        return FeaturedResourceFactory__uget_list(this)
    return 0
    return 0
}
var jls_c23592a08390 int64 = 0
var jls_0283e8b1c99b int64 = 0
var jls_a9d4104bec63 int64 = 0
var jls_0812e439d5fd int64 = 0
var jls_85a6612ab890 int64 = 0
var jls_13ed343c8f2e int64 = 0
var jls_8fd3e12f029d int64 = 0
var jls_65e2db700463 int64 = 0
var jls_3c4f581a4f6e int64 = 0

