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
// jpackage org.allbinary.image

// jclass AnimationFrameToImageUtil extends Object
var AnimationFrameToImageUtil__sinit int64 = 0
var AnimationFrameToImageUtil__sv_instance int64 = 0
func AnimationFrameToImageUtil__sget_instance() int64 {
    AnimationFrameToImageUtil__clinit()
    return AnimationFrameToImageUtil__sv_instance
    return 0
}
func AnimationFrameToImageUtil__sset_instance(v int64) int64 {
    AnimationFrameToImageUtil__clinit()
    AnimationFrameToImageUtil__sv_instance = v
    return v
    return 0
}
func AnimationFrameToImageUtil__clinit() int64 {
    if (AnimationFrameToImageUtil__sinit != 0) {
        return 0
    }
    AnimationFrameToImageUtil__sinit = 1
    Object__clinit()
    AnimationFrameToImageUtil__sv_instance = AnimationFrameToImageUtil__new_0()
    return 0
    return 0
}
func AnimationFrameToImageUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func AnimationFrameToImageUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnimationFrameToImageUtil__initFields(this)
    return 0
}
func AnimationFrameToImageUtil__new_0() int64 {
    AnimationFrameToImageUtil__clinit()
    var this int64 = jnew(jcid_AnimationFrameToImageUtil, jsize_AnimationFrameToImageUtil)
    _ = this
    AnimationFrameToImageUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnimationFrameToImageUtil__s_getInstance_0() int64 {
    AnimationFrameToImageUtil__clinit()
        return AnimationFrameToImageUtil__sget_instance()
    return 0
    return 0
}
func AnimationFrameToImageUtil__m_getInstanceTranslate_3__pIIO(this int64, p_width int64, p_height int64, p_animationInterface int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        var l_image int64 = jm_get_3__hSII(GameFeatureImageCacheFactory__s_getInstance_0(), jm_getName_0(jr_classObject(jclass(AnimationFrameToImageUtil__sget_instance()))), (jishr((ji(l_width * 3)), 1)), (jishr((ji(l_height * 3)), 1)))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_graphics int64 = jm_getGraphics_0(l_image)
        _ = l_graphics
        if (jexc != 0) {
    return 0
    }
        var l_tranlateX int64 = (jishr(l_width, 2))
        _ = l_tranlateX
        var l_tranlateY int64 = (jishr(l_height, 2))
        _ = l_tranlateY
        jm_translate_2__hII(l_graphics, l_tranlateX, l_tranlateY)
        if (jexc != 0) {
    return 0
    }
        jm_paintXY_3__hOII__xGraphics_int_int(l_animationInterface, l_graphics, 0, 0)
        if (jexc != 0) {
    return 0
    }
        jm_translate_2__hII(l_graphics, ji(0 - l_tranlateX), ji(0 - l_tranlateY))
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}
func AnimationFrameToImageUtil__m_getInstanceWH_3__pIIO(this int64, p_width int64, p_height int64, p_animationInterface int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        var l_image int64 = jm_get_3__hSII(GameFeatureImageCacheFactory__s_getInstance_0(), jm_getName_0(jr_classObject(jclass(AnimationFrameToImageUtil__sget_instance()))), l_width, l_height)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        var l_graphics int64 = jm_getGraphics_0(l_image)
        _ = l_graphics
        if (jexc != 0) {
    return 0
    }
        jm_paintXY_3__hOII__xGraphics_int_int(l_animationInterface, l_graphics, 0, 0)
        if (jexc != 0) {
    return 0
    }
        return l_image
    return 0
    return 0
}

