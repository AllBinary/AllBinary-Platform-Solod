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
// jpackage org.allbinary.media.image

// jclass ImageCreationUtil extends Object
var ImageCreationUtil__sinit int64 = 0
var ImageCreationUtil__sv_instance int64 = 0
func ImageCreationUtil__sget_instance() int64 {
    ImageCreationUtil__clinit()
    return ImageCreationUtil__sv_instance
    return 0
}
func ImageCreationUtil__sset_instance(v int64) int64 {
    ImageCreationUtil__clinit()
    ImageCreationUtil__sv_instance = v
    return v
    return 0
}
func ImageCreationUtil__clinit() int64 {
    if (ImageCreationUtil__sinit != 0) {
        return 0
    }
    ImageCreationUtil__sinit = 1
    Object__clinit()
    ImageCreationUtil__sv_instance = ImageCreationUtil__new_0()
    return 0
    return 0
}
func ImageCreationUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageCreationUtil__s_getInstance_0() int64 {
    ImageCreationUtil__clinit()
        return ImageCreationUtil__sget_instance()
    return 0
    return 0
}
func ImageCreationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageCreationUtil__initFields(this)
    return 0
    return 0
}
func ImageCreationUtil__new_0() int64 {
    ImageCreationUtil__clinit()
    var this int64 = jnew(jcid_ImageCreationUtil, jsize_ImageCreationUtil)
    _ = this
    ImageCreationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageCreationUtil__m_createImageWH_2__pII(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_image int64 = jm_get_3__hSII(GameFeatureImageCacheFactory__s_getInstance_0(), jm_getName_0(jr_classObject(jclass(this))), l_width, l_height)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}
func ImageCreationUtil__m_createImage_4__pIIDD(this int64, p_width int64, p_height int64, p_maxScaleX int64, p_maxScaleY int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_maxScaleX int64 = p_maxScaleX
    _ = l_maxScaleX
    var l_maxScaleY int64 = p_maxScaleY
    _ = l_maxScaleY
        var l_image int64 = jm_get_3__hSII(GameFeatureImageCacheFactory__s_getInstance_0(), jm_getName_0(jr_classObject(jclass(this))), ji(jr_d2i((jd2f(jd(jf(jd2f(jl2d(l_width))) * jf(l_maxScaleX))))) + 1), ji(jr_d2i((jd2f(jd(jf(jd2f(jl2d(l_height))) * jf(l_maxScaleY))))) + 1))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}

