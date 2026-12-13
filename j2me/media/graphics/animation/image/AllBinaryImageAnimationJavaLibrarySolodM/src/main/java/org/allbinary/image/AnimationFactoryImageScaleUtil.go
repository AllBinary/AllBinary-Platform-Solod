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
// jpackage org.allbinary.image

// jclass AnimationFactoryImageScaleUtil extends Object
// jfield AnimationFactoryImageScaleUtil imageScaleUtil
var AnimationFactoryImageScaleUtil__sinit int64 = 0
var AnimationFactoryImageScaleUtil__sv_instance int64 = 0
func AnimationFactoryImageScaleUtil__sget_instance() int64 {
    AnimationFactoryImageScaleUtil__clinit()
    return AnimationFactoryImageScaleUtil__sv_instance
    return 0
}
func AnimationFactoryImageScaleUtil__sset_instance(v int64) int64 {
    AnimationFactoryImageScaleUtil__clinit()
    AnimationFactoryImageScaleUtil__sv_instance = v
    return v
    return 0
}
func AnimationFactoryImageScaleUtil__clinit() int64 {
    if (AnimationFactoryImageScaleUtil__sinit != 0) {
        return 0
    }
    AnimationFactoryImageScaleUtil__sinit = 1
    Object__clinit()
    AnimationFactoryImageScaleUtil__sv_instance = AnimationFactoryImageScaleUtil__new_0()
    return 0
    return 0
}
func AnimationFactoryImageScaleUtil__initFields(this int64) int64 {
    AnimationFactoryImageScaleUtil__uset_imageScaleUtil(this, ImageJ2MEScaleUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AnimationFactoryImageScaleUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnimationFactoryImageScaleUtil__initFields(this)
    return 0
}
func AnimationFactoryImageScaleUtil__new_0() int64 {
    AnimationFactoryImageScaleUtil__clinit()
    var this int64 = jnew(jcid_AnimationFactoryImageScaleUtil, jsize_AnimationFactoryImageScaleUtil)
    _ = this
    AnimationFactoryImageScaleUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnimationFactoryImageScaleUtil__s_getInstance_0() int64 {
    AnimationFactoryImageScaleUtil__clinit()
        return AnimationFactoryImageScaleUtil__sget_instance()
    return 0
    return 0
}
func AnimationFactoryImageScaleUtil__m_createImage_5__pOIIII(this int64, p_image int64, p_width int64, p_height int64, p_scaleWidth int64, p_scaleHeight int64) int64 {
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
        var l_scaledImage int64 = 0
        _ = l_scaledImage
        if jt(jb(jt(jb(l_scaleWidth != 0)) && jt(jb(l_scaleHeight != 0)))) {
            var l_scaleX int64 = jd2f(jd(jf((jd2f(jl2d(l_scaleWidth)))) / jf((jd2f(jl2d(l_width))))))
            _ = l_scaleX
            var l_scaleY int64 = jd2f(jd(jf((jd2f(jl2d(l_scaleHeight)))) / jf((jd2f(jl2d(l_height))))))
            _ = l_scaleY
            if jt(jb(jt((jb(jt(jb(jf(l_scaleX) == jf(jd(1.0)))) && jt(jb(jf(l_scaleY) == jf(jd(1.0))))))) || jt((jb(jt(jb(jf(l_scaleX) == jf(jd(0.0)))) || jt(jb(jf(l_scaleY) == jf(jd(0.0))))))))) {
                l_scaledImage = l_image
            } else {
                var l_scaledWidth int64 = jr_d2i((jd2f(jd(jf(l_scaleX) * jf(jd2f(jl2d(l_width)))))))
                _ = l_scaledWidth
                var l_scaledHeight int64 = jr_d2i((jd2f(jd(jf(l_scaleY) * jf(jd2f(jl2d(l_height)))))))
                _ = l_scaledHeight
                l_scaledImage = jm_scale_3__hOII__xImage_int_int(AnimationFactoryImageScaleUtil__uget_imageScaleUtil(this), l_image, l_scaledWidth, l_scaledHeight)
                if (jexc != 0) {
    return 0
    }
            }
        } else {
            l_scaledImage = l_image
        }
        return l_scaledImage
    return 0
    return 0
}
func AnimationFactoryImageScaleUtil__m_processAdjust_1__pO(this int64, p_baseImageAnimationFactory int64) int64 {
    var l_baseImageAnimationFactory int64 = p_baseImageAnimationFactory
    _ = l_baseImageAnimationFactory
        var l_scaleProperties int64 = jm_getScalePropertiesP_0(l_baseImageAnimationFactory)
        _ = l_scaleProperties
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jgetf_scaleWidth(l_scaleProperties) != 0)) && jt(jb(jgetf_scaleHeight(l_scaleProperties) != 0)))) {
            var l_animationFactoryInitializationVisitor int64 = jm_getAnimationFactoryInitializationVisitorP_0(l_baseImageAnimationFactory)
            _ = l_animationFactoryInitializationVisitor
            if (jexc != 0) {
    return 0
    }
            var l_scaleX int64 = jd2f(jd(jf((jd2f(jl2d(jgetf_scaleWidth(l_scaleProperties))))) / jf((jd2f(jl2d(jgetf_width(l_animationFactoryInitializationVisitor)))))))
            _ = l_scaleX
            var l_scaleY int64 = jd2f(jd(jf((jd2f(jl2d(jgetf_scaleHeight(l_scaleProperties))))) / jf((jd2f(jl2d(jgetf_height(l_animationFactoryInitializationVisitor)))))))
            _ = l_scaleY
            if jt(jb(jt((jb(jt(jb(jf(l_scaleX) == jf(jd(1.0)))) && jt(jb(jf(l_scaleY) == jf(jd(1.0))))))) || jt((jb(jt(jb(jf(l_scaleX) == jf(jd(0.0)))) || jt(jb(jf(l_scaleY) == jf(jd(0.0))))))))) {
            } else {
                jsetf_dx(l_animationFactoryInitializationVisitor, jr_d2i((jd2f(jd(jf(jd2f(jl2d(jgetf_originalDx(l_animationFactoryInitializationVisitor)))) * jf(l_scaleX))))))
                jsetf_dy(l_animationFactoryInitializationVisitor, jr_d2i((jd2f(jd(jf(jd2f(jl2d(jgetf_originalDy(l_animationFactoryInitializationVisitor)))) * jf(l_scaleY))))))
            }
        } else {
        }
    return 0
    return 0
}

