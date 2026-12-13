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

// jclass ImageCopyUtil extends Object
// jfield ImageCopyUtil logUtil commonStrings imageCreationUtil anchor gameFeatureFactory features NO_COPY
var ImageCopyUtil__sinit int64 = 0
var ImageCopyUtil__sv_instance int64 = 0
func ImageCopyUtil__sget_instance() int64 {
    ImageCopyUtil__clinit()
    return ImageCopyUtil__sv_instance
    return 0
}
func ImageCopyUtil__sset_instance(v int64) int64 {
    ImageCopyUtil__clinit()
    ImageCopyUtil__sv_instance = v
    return v
    return 0
}
func ImageCopyUtil__clinit() int64 {
    if (ImageCopyUtil__sinit != 0) {
        return 0
    }
    ImageCopyUtil__sinit = 1
    Object__clinit()
    ImageCopyUtil__sv_instance = ImageCopyUtil__new_0()
    return 0
    return 0
}
func ImageCopyUtil__initFields(this int64) int64 {
    ImageCopyUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_imageCreationUtil(this, ImageCreationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_gameFeatureFactory(this, GameFeatureFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_features(this, Features__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__uset_NO_COPY(this, jr_literal(&jls_b790a2885708, "J2ME does not need to copy images after initial loading"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageCopyUtil__s_getInstance_0() int64 {
    ImageCopyUtil__clinit()
        return ImageCopyUtil__sget_instance()
    return 0
    return 0
}
func ImageCopyUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageCopyUtil__initFields(this)
    return 0
    return 0
}
func ImageCopyUtil__new_0() int64 {
    ImageCopyUtil__clinit()
    var this int64 = jnew(jcid_ImageCopyUtil, jsize_ImageCopyUtil)
    _ = this
    ImageCopyUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageCopyUtil__m_createImageForRotation_1__pO(this int64, p_originalImage int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
        return jm_createImage_1__hO__xImage(this, l_originalImage)
    return 0
    return 0
}
func ImageCopyUtil__m_createImage_1__pO(this int64, p_originalImage int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
        if jt(jnot(jm_isFeature_1__hU(ImageCopyUtil__uget_features(this), jgetf_POST_IMAGE_LOADING_MODIFICATION(ImageCopyUtil__uget_gameFeatureFactory(this))))) {
            jm_put_4__hSOSO(ImageCopyUtil__uget_logUtil(this), ImageCopyUtil__uget_NO_COPY(this), this, jgetf_CONSTRUCTOR(ImageCopyUtil__uget_commonStrings(this)), Exception__new_0())
            if (jexc != 0) {
    return 0
    }
            return l_originalImage
        }
        var l_image int64 = jm_createImageWH_2__hII(ImageCopyUtil__uget_imageCreationUtil(this), jm_getWidth_0(l_originalImage), jm_getHeight_0(l_originalImage))
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isMutable_0(l_image)) {
            jm_drawImage_4__hOIII__xImage_int_int_int(jm_getGraphics_0(l_image), l_originalImage, 0, 0, ImageCopyUtil__uget_anchor(this))
            if (jexc != 0) {
    return 0
    }
            return l_image
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_29d57fce40d7, "Not Mutable")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ImageCopyUtil__m_createImageScale_3__pODZ(this int64, p_originalImage int64, p_canvasScale int64, p_resize int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_canvasScale int64 = p_canvasScale
    _ = l_canvasScale
    var l_resize int64 = p_resize
    _ = l_resize
        if jt(jnot(jm_isFeature_1__hU(ImageCopyUtil__uget_features(this), jgetf_POST_IMAGE_LOADING_MODIFICATION(ImageCopyUtil__uget_gameFeatureFactory(this))))) {
            jm_put_4__hSOSO(ImageCopyUtil__uget_logUtil(this), ImageCopyUtil__uget_NO_COPY(this), this, jgetf_CONSTRUCTOR(ImageCopyUtil__uget_commonStrings(this)), Exception__new_0())
            if (jexc != 0) {
    return 0
    }
            return l_originalImage
        }
        var l_newWidth int64 = jr_d2i((jd2f(jd(jf(jd2f(jl2d(jm_getWidth_0(l_originalImage)))) * jf(l_canvasScale)))))
        _ = l_newWidth
        if (jexc != 0) {
    return 0
    }
        var l_newHeight int64 = jr_d2i((jd2f(jd(jf(jd2f(jl2d(jm_getHeight_0(l_originalImage)))) * jf(l_canvasScale)))))
        _ = l_newHeight
        if (jexc != 0) {
    return 0
    }
        if jt(l_resize) {
            if jt(jb(l_newWidth < l_newHeight)) {
                l_newWidth = l_newHeight
            }
            if jt(jb(l_newHeight < l_newWidth)) {
                l_newHeight = l_newWidth
            }
        }
        var l_image int64 = jm_createImageWH_2__hII(ImageCopyUtil__uget_imageCreationUtil(this), l_newWidth, l_newHeight)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isMutable_0(l_image)) {
            var l_halfWidthDelta int64 = jidiv((ji(l_newWidth - jm_getWidth_0(l_originalImage))), 2)
            _ = l_halfWidthDelta
            if (jexc != 0) {
    return 0
    }
            var l_halfHeightDelta int64 = jidiv((ji(l_newHeight - jm_getHeight_0(l_originalImage))), 2)
            _ = l_halfHeightDelta
            if (jexc != 0) {
    return 0
    }
            var l_graphics int64 = jm_getGraphics_0(l_image)
            _ = l_graphics
            if (jexc != 0) {
    return 0
    }
            jm_drawImage_4__hOIII__xImage_int_int_int(l_graphics, l_originalImage, l_halfWidthDelta, l_halfHeightDelta, ImageCopyUtil__uget_anchor(this))
            if (jexc != 0) {
    return 0
    }
            return l_image
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_29d57fce40d7, "Not Mutable")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_b790a2885708 int64 = 0
var jls_29d57fce40d7 int64 = 0

