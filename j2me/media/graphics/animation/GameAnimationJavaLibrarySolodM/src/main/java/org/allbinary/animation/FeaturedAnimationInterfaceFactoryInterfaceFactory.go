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
// jpackage org.allbinary.animation

// jclass FeaturedAnimationInterfaceFactoryInterfaceFactory extends FeaturedResourceFactory
var FeaturedAnimationInterfaceFactoryInterfaceFactory__sinit int64 = 0
var FeaturedAnimationInterfaceFactoryInterfaceFactory__sv_INSTANCE int64 = 0
func FeaturedAnimationInterfaceFactoryInterfaceFactory__sget_INSTANCE() int64 {
    FeaturedAnimationInterfaceFactoryInterfaceFactory__clinit()
    return FeaturedAnimationInterfaceFactoryInterfaceFactory__sv_INSTANCE
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__sset_INSTANCE(v int64) int64 {
    FeaturedAnimationInterfaceFactoryInterfaceFactory__clinit()
    FeaturedAnimationInterfaceFactoryInterfaceFactory__sv_INSTANCE = v
    return v
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__clinit() int64 {
    if (FeaturedAnimationInterfaceFactoryInterfaceFactory__sinit != 0) {
        return 0
    }
    FeaturedAnimationInterfaceFactoryInterfaceFactory__sinit = 1
    FeaturedResourceFactory__clinit()
    FeaturedAnimationInterfaceFactoryInterfaceFactory__sv_INSTANCE = FeaturedAnimationInterfaceFactoryInterfaceFactory__new_0()
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__init_0(this int64) int64 {
    FeaturedResourceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    FeaturedAnimationInterfaceFactoryInterfaceFactory__initFields(this)
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__new_0() int64 {
    FeaturedAnimationInterfaceFactoryInterfaceFactory__clinit()
    var this int64 = jnew(jcid_FeaturedAnimationInterfaceFactoryInterfaceFactory, jsize_FeaturedAnimationInterfaceFactoryInterfaceFactory)
    _ = this
    FeaturedAnimationInterfaceFactoryInterfaceFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0() int64 {
    FeaturedAnimationInterfaceFactoryInterfaceFactory__clinit()
        return FeaturedAnimationInterfaceFactoryInterfaceFactory__sget_INSTANCE()
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__m_getRectangle_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        return jm_getRectangleXY_3__hSII(this, l_resource, 0, 0)
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__m_getRectangleXY_3__pSII(this int64, p_resource int64, p_x int64, p_y int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        var l_pointFactory int64 = PointFactory__s_getInstance_0()
        _ = l_pointFactory
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = jm_getList_0(this)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_scale int64 = jm_intValue_0(jm_getValue_0(jgetf_SCALE(GameConfigurationCentral__s_getInstance_0())))
        _ = l_scale
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(jm_getList_0(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69182 bool = true
_ = jfirst_N69182
            for {
                if (!jfirst_N69182) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69182 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_featureInterface int64 = jr_aget(jgetf_objectArray(l_list), l_index)
            _ = l_featureInterface
            if (jexc != 0) {
    break
    }
            if jt(jm_isFeature_0(l_featureInterface)) {
                var l_rectangle int64 = jm_getRectangle_1__hS(l_featureInterface, l_resource)
                _ = l_rectangle
                if (jexc != 0) {
    break
    }
                if jt(jb(l_rectangle != RectangleFactory__sget_SINGLETON())) {
                    return Rectangle__new_3(jm_createXY_2__hII(l_pointFactory, l_x, l_y), (jishr((ji(jm_getWidth_0(l_rectangle) * l_scale)), 1)), (jishr((ji(jm_getHeight_0(l_rectangle) * l_scale)), 1)))
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_364ec98809d8, "No rectangle available for current feature selection or Resource: ")), l_resource))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__m_getProcedural_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        return jm_getBasicAnimationInterfaceFactoryInstance_1__hS(this, l_resource)
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__m_get_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        return jm_getBasicAnimationInterfaceFactoryInstance_1__hS(this, l_resource)
    return 0
    return 0
}
func FeaturedAnimationInterfaceFactoryInterfaceFactory__m_getBasicAnimationInterfaceFactoryInstance_1__pS(this int64, p_resource int64) int64 {
    var l_resource int64 = p_resource
    _ = l_resource
        var l_list int64 = jm_getList_0(this)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_resourceTypeAvailableList int64 = BasicArrayListD__new_0()
        _ = l_resourceTypeAvailableList
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(jm_getList_0(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_featureInterface int64 = 0
        _ = l_featureInterface
        var l_animationInterfaceFactoryInterface int64 = 0
        _ = l_animationInterfaceFactoryInterface
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N70174 bool = true
_ = jfirst_N70174
            for {
                if (!jfirst_N70174) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70174 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_featureInterface = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            if jt(jm_isFeature_0(l_featureInterface)) {
                jm_add_1__hO__xFeatureResourceAnimationInterfaceFactoryInterface(l_resourceTypeAvailableList, l_featureInterface)
                if (jexc != 0) {
    break
    }
                l_animationInterfaceFactoryInterface = jm_getBasicAnimationInterfaceFactoryInstance_1__hS(l_featureInterface, l_resource)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_animationInterfaceFactoryInterface != NullAnimationFactory__sget_NULL_NOT_FOR_USE_ANIMATION_FACTORY())) {
                    return l_animationInterfaceFactoryInterface
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_size_0(l_resourceTypeAvailableList) > 0)) {
            var l_NO_ANIMATION_AVAILABLE_FROM int64 = jr_literal(&jls_8a0ab6f90738, "No animation available from: ")
            _ = l_NO_ANIMATION_AVAILABLE_FROM
            var l_FOR_FACTORIES int64 = jr_literal(&jls_3729b0e149dd, " factories: ")
            _ = l_FOR_FACTORIES
            var l_FOR_RESOURCE int64 = jr_literal(&jls_0493df087cc1, " for Resource: ")
            _ = l_FOR_RESOURCE
            var l_HAS_KEY int64 = jr_literal(&jls_9e7206e3c7d9, " has: ")
            _ = l_HAS_KEY
            var l_RESOURCES_LABEL int64 = jr_literal(&jls_d983178502fb, " resources ")
            _ = l_RESOURCES_LABEL
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, l_NO_ANIMATION_AVAILABLE_FROM)
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_resourceTypeAvailableList))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jgetf_FORWARD_SLASH(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, l_size)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, l_FOR_FACTORIES)
            if (jexc != 0) {
    return 0
    }
            var l_size2 int64 = jm_size_0(l_resourceTypeAvailableList)
            _ = l_size2
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71419 bool = true
_ = jfirst_N71419
                for {
                    if (!jfirst_N71419) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71419 = false
                    if (!jt(jb(l_index < l_size2))) {
                        break
                    }
                jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_get_1__hI(l_resourceTypeAvailableList, l_index)))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, l_FOR_RESOURCE)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, l_resource)
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71660 bool = true
_ = jfirst_N71660
                for {
                    if (!jfirst_N71660) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71660 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
                if (jexc != 0) {
    break
    }
                l_featureInterface = jr_aget(jgetf_objectArray(l_list), l_index)
                if (jexc != 0) {
    break
    }
                if jt(jm_isFeature_0(l_featureInterface)) {
                    jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xFeatureResourceAnimationInterfaceFactoryInterface(StringUtil__s_getInstance_0(), l_featureInterface))
                    if (jexc != 0) {
    break
    }
                    jm_append_1__hS(l_stringBuffer, l_HAS_KEY)
                    if (jexc != 0) {
    break
    }
                    jm_appendint_1__hI(l_stringBuffer, jm_size_0(jm_getHashtable_0(l_featureInterface)))
                    if (jexc != 0) {
    break
    }
                    jm_append_1__hS(l_stringBuffer, l_RESOURCES_LABEL)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
            jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N70538 bool = true
_ = jfirst_N70538
                for {
                    if (!jfirst_N70538) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N70538 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_featureInterface = jr_aget(jgetf_objectArray(l_list), l_index)
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jm_toString_0(l_featureInterface))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
            var l_result int64 = jm_toString_0(l_stringBuffer)
            _ = l_result
            if (jexc != 0) {
    return 0
    }
            jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
            if (jexc != 0) {
    return 0
    }
            jthrow(Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c57e16b73c59, "No feature resource type available for Resource: ")), l_resource), jr_literal(&jls_61a8902718d1, " Resource Factories Available: ")), l_result))))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_364ec98809d8 int64 = 0
var jls_8a0ab6f90738 int64 = 0
var jls_3729b0e149dd int64 = 0
var jls_0493df087cc1 int64 = 0
var jls_9e7206e3c7d9 int64 = 0
var jls_d983178502fb int64 = 0
var jls_c57e16b73c59 int64 = 0
var jls_61a8902718d1 int64 = 0

