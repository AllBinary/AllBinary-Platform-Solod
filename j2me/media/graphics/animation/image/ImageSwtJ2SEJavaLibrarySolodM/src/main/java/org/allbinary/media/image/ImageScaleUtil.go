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

// jclass ImageScaleUtil extends Object
// jfield ImageScaleUtil logUtil commonStrings imageCopyUtil gameFeatureFactory features NO_COPY
var ImageScaleUtil__sinit int64 = 0
var ImageScaleUtil__sv_instance int64 = 0
func ImageScaleUtil__sget_instance() int64 {
    ImageScaleUtil__clinit()
    return ImageScaleUtil__sv_instance
    return 0
}
func ImageScaleUtil__sset_instance(v int64) int64 {
    ImageScaleUtil__clinit()
    ImageScaleUtil__sv_instance = v
    return v
    return 0
}
func ImageScaleUtil__clinit() int64 {
    if (ImageScaleUtil__sinit != 0) {
        return 0
    }
    ImageScaleUtil__sinit = 1
    Object__clinit()
    ImageScaleUtil__sv_instance = ImageScaleUtil__new_0()
    return 0
    return 0
}
func ImageScaleUtil__initFields(this int64) int64 {
    ImageScaleUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__uset_imageCopyUtil(this, ImageCopyUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__uset_gameFeatureFactory(this, GameFeatureFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__uset_features(this, Features__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__uset_NO_COPY(this, jr_literal(&jls_8d75f94d4451, "SWT should not copy images after initial loading as the alpha is not honored"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageScaleUtil__s_getInstance_0() int64 {
    ImageScaleUtil__clinit()
        return ImageScaleUtil__sget_instance()
    return 0
    return 0
}
func ImageScaleUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageScaleUtil__initFields(this)
    return 0
    return 0
}
func ImageScaleUtil__new_0() int64 {
    ImageScaleUtil__clinit()
    var this int64 = jnew(jcid_ImageScaleUtil, jsize_ImageScaleUtil)
    _ = this
    ImageScaleUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageScaleUtil__m_createImage2_7__pOODDDDZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64) int64 {
    var l_imageCache int64 = p_imageCache
    _ = l_imageCache
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_scaleNominatorX int64 = p_scaleNominatorX
    _ = l_scaleNominatorX
    var l_scaleDenominatorX int64 = p_scaleDenominatorX
    _ = l_scaleDenominatorX
    var l_scaleNominatorY int64 = p_scaleNominatorY
    _ = l_scaleNominatorY
    var l_scaleDenominatorY int64 = p_scaleDenominatorY
    _ = l_scaleDenominatorY
    var l_cached int64 = p_cached
    _ = l_cached
        return jm_createImage3_8__hOODDDDZZ__xImageCache_Image_float_float_float_float_boolean_boolean(this, l_imageCache, l_originalImage, l_scaleNominatorX, l_scaleDenominatorX, l_scaleNominatorY, l_scaleDenominatorY, l_cached, 1)
    return 0
    return 0
}
func ImageScaleUtil__m_createImage3_8__pOODDDDZZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64, p_mutable int64) int64 {
    var l_imageCache int64 = p_imageCache
    _ = l_imageCache
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_scaleNominatorX int64 = p_scaleNominatorX
    _ = l_scaleNominatorX
    var l_scaleDenominatorX int64 = p_scaleDenominatorX
    _ = l_scaleDenominatorX
    var l_scaleNominatorY int64 = p_scaleNominatorY
    _ = l_scaleNominatorY
    var l_scaleDenominatorY int64 = p_scaleDenominatorY
    _ = l_scaleDenominatorY
    var l_cached int64 = p_cached
    _ = l_cached
    var l_mutable int64 = p_mutable
    _ = l_mutable
        if jt(jnot(jm_isFeature_1__hU(ImageScaleUtil__uget_features(this), jgetf_POST_IMAGE_LOADING_MODIFICATION(ImageScaleUtil__uget_gameFeatureFactory(this))))) {
            jm_putF_3__hSOS(ImageScaleUtil__uget_logUtil(this), ImageScaleUtil__uget_NO_COPY(this), this, jgetf_CONSTRUCTOR(ImageScaleUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            return l_originalImage
        }
        var l_width int64 = jm_getWidth_0(l_originalImage)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getHeight_0(l_originalImage)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_scaleX int64 = jd2f(jd(jf(l_scaleNominatorX) / jf(l_scaleDenominatorX)))
        _ = l_scaleX
        var l_scaleY int64 = jd2f(jd(jf(l_scaleNominatorY) / jf(l_scaleDenominatorY)))
        _ = l_scaleY
        var l_scaledImage int64 = jm_createImageWH_4__hOIIZ__xImage_int_int_boolean(ImageScaleUtil__uget_imageCopyUtil(this), l_originalImage, jr_d2i((jd2f(jd(jf(l_scaleX) * jf(jd2f(jl2d(l_width))))))), jr_d2i((jd2f(jd(jf(l_scaleY) * jf(jd2f(jl2d(l_height))))))), l_mutable)
        _ = l_scaledImage
        if (jexc != 0) {
    return 0
    }
        return l_scaledImage
    return 0
    return 0
}
func ImageScaleUtil__m_scale2_8__pOAAIDDDD(this int64, p_originalImage int64, p_originalImageArray int64, p_ximageToShowArray int64, p_unused int64, p_scaleX int64, p_scaleY int64, p_maxScaleX int64, p_maxScaleY int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_originalImageArray int64 = p_originalImageArray
    _ = l_originalImageArray
    var l_ximageToShowArray int64 = p_ximageToShowArray
    _ = l_ximageToShowArray
    var l_unused int64 = p_unused
    _ = l_unused
    var l_scaleX int64 = p_scaleX
    _ = l_scaleX
    var l_scaleY int64 = p_scaleY
    _ = l_scaleY
    var l_maxScaleX int64 = p_maxScaleX
    _ = l_maxScaleX
    var l_maxScaleY int64 = p_maxScaleY
    _ = l_maxScaleY
        jm_scale_9__hOAAIDDDDZ(this, l_originalImage, l_originalImageArray, l_ximageToShowArray, l_unused, l_scaleX, l_scaleY, l_maxScaleX, l_maxScaleY, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageScaleUtil__m_scale_9__pOAAIDDDDZ(this int64, p_originalImage int64, p_originalImageArray int64, p_ximageToShowArray int64, p_unused int64, p_scaleX int64, p_scaleY int64, p_maxScaleX int64, p_maxScaleY int64, p_mutable int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_originalImageArray int64 = p_originalImageArray
    _ = l_originalImageArray
    var l_ximageToShowArray int64 = p_ximageToShowArray
    _ = l_ximageToShowArray
    var l_unused int64 = p_unused
    _ = l_unused
    var l_scaleX int64 = p_scaleX
    _ = l_scaleX
    var l_scaleY int64 = p_scaleY
    _ = l_scaleY
    var l_maxScaleX int64 = p_maxScaleX
    _ = l_maxScaleX
    var l_maxScaleY int64 = p_maxScaleY
    _ = l_maxScaleY
    var l_mutable int64 = p_mutable
    _ = l_mutable
        var l_width int64 = jm_getWidth_0(l_originalImage)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getHeight_0(l_originalImage)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_scaledImage int64 = jm_createImageWH_4__hOIIZ__xImage_int_int_boolean(ImageScaleUtil__uget_imageCopyUtil(this), l_originalImage, jr_d2i((jd2f(jd(jf(l_scaleX) * jf(jd2f(jl2d(l_width))))))), jr_d2i((jd2f(jd(jf(l_scaleY) * jf(jd2f(jl2d(l_height))))))), l_mutable)
        _ = l_scaledImage
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_originalImageArray, 0, l_scaledImage)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_8d75f94d4451 int64 = 0

