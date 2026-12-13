// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.image.sprite

// jclass AnimationFactorySpriteScaleUtil extends Object
// jfield AnimationFactorySpriteScaleUtil imageCache imageScaleUtil openGLUtil j2seMath openGLESImageExclusionUtil
var AnimationFactorySpriteScaleUtil__sinit int64 = 0
var AnimationFactorySpriteScaleUtil__sv_instance int64 = 0
func AnimationFactorySpriteScaleUtil__sget_instance() int64 {
    AnimationFactorySpriteScaleUtil__clinit()
    return AnimationFactorySpriteScaleUtil__sv_instance
    return 0
}
func AnimationFactorySpriteScaleUtil__sset_instance(v int64) int64 {
    AnimationFactorySpriteScaleUtil__clinit()
    AnimationFactorySpriteScaleUtil__sv_instance = v
    return v
    return 0
}
func AnimationFactorySpriteScaleUtil__clinit() int64 {
    if (AnimationFactorySpriteScaleUtil__sinit != 0) {
        return 0
    }
    AnimationFactorySpriteScaleUtil__sinit = 1
    Object__clinit()
    AnimationFactorySpriteScaleUtil__sv_instance = AnimationFactorySpriteScaleUtil__new_0()
    return 0
    return 0
}
func AnimationFactorySpriteScaleUtil__initFields(this int64) int64 {
    AnimationFactorySpriteScaleUtil__uset_imageCache(this, ImageCacheFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AnimationFactorySpriteScaleUtil__uset_imageScaleUtil(this, ImageScaleUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AnimationFactorySpriteScaleUtil__uset_openGLUtil(this, OpenGLUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AnimationFactorySpriteScaleUtil__uset_j2seMath(this, J2SEMath__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    AnimationFactorySpriteScaleUtil__uset_openGLESImageExclusionUtil(this, OpenGLESImageExclusionUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnimationFactorySpriteScaleUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnimationFactorySpriteScaleUtil__initFields(this)
    return 0
}
func AnimationFactorySpriteScaleUtil__new_0() int64 {
    AnimationFactorySpriteScaleUtil__clinit()
    var this int64 = jnew(jcid_AnimationFactorySpriteScaleUtil, jsize_AnimationFactorySpriteScaleUtil)
    _ = this
    AnimationFactorySpriteScaleUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnimationFactorySpriteScaleUtil__s_getInstance_0() int64 {
    AnimationFactorySpriteScaleUtil__clinit()
        return AnimationFactorySpriteScaleUtil__sget_instance()
    return 0
    return 0
}
func AnimationFactorySpriteScaleUtil__m_createImage_5__pOIIII(this int64, p_image int64, p_width int64, p_height int64, p_scaleWidth int64, p_scaleHeight int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_scaleWidth int64 = p_scaleWidth
    _ = l_scaleWidth
    var l_scaleHeight int64 = p_scaleHeight
    _ = l_scaleHeight
        var l_spriteFactory int64 = SpriteFactory__s_getInstance_0()
        _ = l_spriteFactory
        if (jexc != 0) {
    return 0
    }
        var l_sprite int64 = 0
        _ = l_sprite
        var l_scaledImage int64 = 0
        _ = l_scaledImage
        if jt(jb(jt(jb(l_scaleWidth != 0)) && jt(jb(l_scaleHeight != 0)))) {
            var l_scaleX int64 = jd2f(jd(jf((jd2f(jl2d(l_scaleWidth)))) / jf((jd2f(jl2d(l_width))))))
            _ = l_scaleX
            var l_scaleY int64 = jd2f(jd(jf((jd2f(jl2d(l_scaleHeight)))) / jf((jd2f(jl2d(l_height))))))
            _ = l_scaleY
            if jt(jb(jt((jb(jt(jb(jf(l_scaleX) == jf(jd(1.0)))) && jt(jb(jf(l_scaleY) == jf(jd(1.0))))))) || jt((jb(jt(jb(jf(l_scaleX) == jf(jd(0.0)))) || jt(jb(jf(l_scaleY) == jf(jd(0.0))))))))) {
                l_scaledImage = jm_addImage_1__hO__xImage(AnimationFactorySpriteScaleUtil__uget_openGLUtil(this), l_image)
                if (jexc != 0) {
    return 0
    }
                l_sprite = jm_createSprite_3__hOII__xImage_int_int(l_spriteFactory, l_scaledImage, l_width, l_height)
                if (jexc != 0) {
    return 0
    }
            } else {
                if jt(jm_isCustomScaling_1__hO__xImage(AnimationFactorySpriteScaleUtil__uget_openGLESImageExclusionUtil(this), l_image)) {
                    var l_width2 int64 = jm_round_1__hD(AnimationFactorySpriteScaleUtil__uget_j2seMath(this), jd2f(jd(jf(jd2f(jl2d((l_scaleWidth)))) - jf(jd(0.5)))))
                    _ = l_width2
                    if (jexc != 0) {
    return 0
    }
                    var l_height2 int64 = jm_round_1__hD(AnimationFactorySpriteScaleUtil__uget_j2seMath(this), jd2f(jd(jf(jd2f(jl2d((l_scaleHeight)))) - jf(jd(0.5)))))
                    _ = l_height2
                    if (jexc != 0) {
    return 0
    }
                    var l_multiplesOf16Width int64 = jidiv(l_width2, 16)
                    _ = l_multiplesOf16Width
                    var l_by16Width int64 = ji(l_multiplesOf16Width * 16)
                    _ = l_by16Width
                    l_scaleX = jd2f(jd(jf((jd2f(jl2d(l_by16Width)))) / jf(jd2f(jl2d(l_width)))))
                    var l_multiplesOf16Height int64 = jidiv(l_height2, 16)
                    _ = l_multiplesOf16Height
                    var l_by16Height int64 = ji(l_multiplesOf16Height * 16)
                    _ = l_by16Height
                    l_scaleY = jd2f(jd(jf((jd2f(jl2d(l_by16Height)))) / jf(jd2f(jl2d(l_height)))))
                    if jt(jb(l_scaleWidth < l_width)) {
                        l_scaleX = jd2f(jd(jf(l_scaleX) * jf(jd(2.35))))
                    }
                    if jt(jb(l_scaleHeight < l_height)) {
                        l_scaleY = jd2f(jd(jf(l_scaleY) * jf(jd(2.35))))
                    }
                }
                l_scaledImage = jm_createImage2_7__hOODDDDZ(AnimationFactorySpriteScaleUtil__uget_imageScaleUtil(this), AnimationFactorySpriteScaleUtil__uget_imageCache(this), l_image, l_scaleX, jd(1.0), l_scaleY, jd(1.0), 1)
                if (jexc != 0) {
    return 0
    }
                l_sprite = jm_createSprite_3__hOII__xImage_int_int(l_spriteFactory, l_scaledImage, jr_d2i((jd2f(jd(jf(jd2f(jl2d(l_width))) * jf(l_scaleX))))), jr_d2i((jd2f(jd(jf(jd2f(jl2d(l_height))) * jf(l_scaleY))))))
                if (jexc != 0) {
    return 0
    }
            }
        } else {
            l_scaledImage = jm_addImage_1__hO__xImage(AnimationFactorySpriteScaleUtil__uget_openGLUtil(this), l_image)
            if (jexc != 0) {
    return 0
    }
            l_sprite = jm_createSprite_3__hOII__xImage_int_int(l_spriteFactory, l_scaledImage, l_width, l_height)
            if (jexc != 0) {
    return 0
    }
        }
        return l_sprite
    return 0
    return 0
}

