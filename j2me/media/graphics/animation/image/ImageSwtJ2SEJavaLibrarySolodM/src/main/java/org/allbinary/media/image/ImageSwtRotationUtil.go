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

// jclass ImageSwtRotationUtil extends Object
// jfield ImageSwtRotationUtil logUtil commonStrings imageUtil gameFeatureFactory features NO_COPY
var ImageSwtRotationUtil__sinit int64 = 0
var ImageSwtRotationUtil__sv_instance int64 = 0
func ImageSwtRotationUtil__sget_instance() int64 {
    ImageSwtRotationUtil__clinit()
    return ImageSwtRotationUtil__sv_instance
    return 0
}
func ImageSwtRotationUtil__sset_instance(v int64) int64 {
    ImageSwtRotationUtil__clinit()
    ImageSwtRotationUtil__sv_instance = v
    return v
    return 0
}
func ImageSwtRotationUtil__clinit() int64 {
    if (ImageSwtRotationUtil__sinit != 0) {
        return 0
    }
    ImageSwtRotationUtil__sinit = 1
    Object__clinit()
    ImageSwtRotationUtil__sv_instance = ImageSwtRotationUtil__new_0()
    return 0
    return 0
}
func ImageSwtRotationUtil__initFields(this int64) int64 {
    ImageSwtRotationUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__uset_gameFeatureFactory(this, GameFeatureFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__uset_features(this, Features__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__uset_NO_COPY(this, jr_literal(&jls_8d75f94d4451, "SWT should not copy images after initial loading as the alpha is not honored"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageSwtRotationUtil__s_getInstance_0() int64 {
    ImageSwtRotationUtil__clinit()
        return ImageSwtRotationUtil__sget_instance()
    return 0
    return 0
}
func ImageSwtRotationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageSwtRotationUtil__initFields(this)
    return 0
    return 0
}
func ImageSwtRotationUtil__new_0() int64 {
    ImageSwtRotationUtil__clinit()
    var this int64 = jnew(jcid_ImageSwtRotationUtil, jsize_ImageSwtRotationUtil)
    _ = this
    ImageSwtRotationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageSwtRotationUtil__m_getRotatedImage_2__pOI(this int64, p_bufferedImage int64, p_totalAngle int64) int64 {
    var l_bufferedImage int64 = p_bufferedImage
    _ = l_bufferedImage
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        if jt(jnot(jm_isFeature_1__hU(ImageSwtRotationUtil__uget_features(this), jgetf_POST_IMAGE_LOADING_MODIFICATION(ImageSwtRotationUtil__uget_gameFeatureFactory(this))))) {
            jm_putF_3__hSOS(ImageSwtRotationUtil__uget_logUtil(this), ImageSwtRotationUtil__uget_NO_COPY(this), this, jgetf_CONSTRUCTOR(ImageSwtRotationUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            return l_bufferedImage
        }
        return l_bufferedImage
    return 0
    return 0
}
func ImageSwtRotationUtil__m_getRotatedImage2_4__pOOOD(this int64, p_bufferedImage int64, p_newBufferedImage int64, p_gc int64, p_angle int64) int64 {
    var l_bufferedImage int64 = p_bufferedImage
    _ = l_bufferedImage
    var l_newBufferedImage int64 = p_newBufferedImage
    _ = l_newBufferedImage
    var l_gc int64 = p_gc
    _ = l_gc
    var l_angle int64 = p_angle
    _ = l_angle
        if jt(jnot(jm_isFeature_1__hU(ImageSwtRotationUtil__uget_features(this), jgetf_POST_IMAGE_LOADING_MODIFICATION(ImageSwtRotationUtil__uget_gameFeatureFactory(this))))) {
            jm_putF_3__hSOS(ImageSwtRotationUtil__uget_logUtil(this), ImageSwtRotationUtil__uget_NO_COPY(this), this, jgetf_CONSTRUCTOR(ImageSwtRotationUtil__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            return l_bufferedImage
        }
        return l_bufferedImage
    return 0
    return 0
}
func ImageSwtRotationUtil__m_rotateImage_4__pOOOI(this int64, p_originalSwtImage int64, p_newSwtImage int64, p_gc int64, p_totalAngle int64) int64 {
    var l_originalSwtImage int64 = p_originalSwtImage
    _ = l_originalSwtImage
    var l_newSwtImage int64 = p_newSwtImage
    _ = l_newSwtImage
    var l_gc int64 = p_gc
    _ = l_gc
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        return jm_getRotatedImage2_4__hOOOI__xSwtGraphicsImage_SwtGraphicsImage_GC_int(this, l_originalSwtImage, l_newSwtImage, l_gc, l_totalAngle)
    return 0
    return 0
}
func ImageSwtRotationUtil__m_getRotatedImageSWT_4__pOOOI(this int64, p_bufferedImage int64, p_newSwtImage int64, p_gc int64, p_totalAngle int64) int64 {
    var l_bufferedImage int64 = p_bufferedImage
    _ = l_bufferedImage
    var l_newSwtImage int64 = p_newSwtImage
    _ = l_newSwtImage
    var l_gc int64 = p_gc
    _ = l_gc
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        return jm_getRotatedImage2_4__hOOOI__xSwtGraphicsImage_SwtGraphicsImage_GC_int(this, l_bufferedImage, l_newSwtImage, l_gc, l_totalAngle)
    return 0
    return 0
}
func ImageSwtRotationUtil__m_getRotatedImages_3__pOII(this int64, p_bufferedImage int64, p_numberOfFrames int64, p_totalAngle int64) int64 {
    var l_bufferedImage int64 = p_bufferedImage
    _ = l_bufferedImage
    var l_numberOfFrames int64 = p_numberOfFrames
    _ = l_numberOfFrames
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        var l_bufferedImageArray int64 = jr_newArray(l_numberOfFrames)
        _ = l_bufferedImageArray
        if (jexc != 0) {
    return 0
    }
        var l_angle int64 = 0
        _ = l_angle
        var l_size int64 = jr_alen(l_bufferedImageArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N76621 bool = true
_ = jfirst_N76621
            for {
                if (!jfirst_N76621) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N76621 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_angle = ji((jidiv(l_totalAngle, l_size)) * l_index)
            jr_aset(l_bufferedImageArray, l_index, jm_getRotatedImage_2__hOI__xSwtGraphicsImage_int(this, l_bufferedImage, l_angle))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_bufferedImageArray
    return 0
    return 0
}
func ImageSwtRotationUtil__m_createSpriteImage_1__pA(this int64, p_bufferedImageArray int64) int64 {
    var l_bufferedImageArray int64 = p_bufferedImageArray
    _ = l_bufferedImageArray
        var l_columns int64 = 9
        _ = l_columns
        var l_rows int64 = 0
        _ = l_rows
        var l_size int64 = jr_alen(l_bufferedImageArray)
        _ = l_size
        if jt(jb(l_size < l_columns)) {
            l_columns = l_size
        }
        l_rows = (jidiv(l_size, l_columns))
        if jt(jb(jirem(l_size, l_columns) != 0)) {
            l_rows = ji(l_rows + 1)
        }
        var l_firstBufferedImage int64 = jr_aget(l_bufferedImageArray, 0)
        _ = l_firstBufferedImage
        if (jexc != 0) {
    return 0
    }
        var l_imageData int64 = jm_getImageData_0(l_firstBufferedImage)
        _ = l_imageData
        if (jexc != 0) {
    return 0
    }
        var l_bufferedImage int64 = jm_create_2__hII(ImageSwtRotationUtil__uget_imageUtil(this), ji(jgetf_width(l_imageData) * l_columns), ji(jgetf_height(l_imageData) * l_rows))
        _ = l_bufferedImage
        if (jexc != 0) {
    return 0
    }
        var l_gc int64 = GC__new_1(l_bufferedImage)
        _ = l_gc
        if (jexc != 0) {
    return 0
    }
        jm_setAntialias_1__hI(l_gc, SWT__sget_ON())
        if (jexc != 0) {
    return 0
    }
        jm_setInterpolation_1__hI(l_gc, SWT__sget_HIGH())
        if (jexc != 0) {
    return 0
    }
        var l_columnIndex int64 = 0
        _ = l_columnIndex
        var l_rowIndex int64 = 0
        _ = l_rowIndex
        var l_nextBufferedImage int64 = 0
        _ = l_nextBufferedImage
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N77611 bool = true
_ = jfirst_N77611
            for {
                if (!jfirst_N77611) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N77611 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jt(jb(jidiv(l_index, 9) != 0)) && jt(jb(jirem(l_index, 9) == 0)))) {
                l_rowIndex = ji(l_rowIndex + 1)
                l_columnIndex = 0
            }
            l_nextBufferedImage = jr_aget(l_bufferedImageArray, l_index)
            if (jexc != 0) {
    break
    }
            l_imageData = jm_getImageData_0(l_nextBufferedImage)
            if (jexc != 0) {
    break
    }
            jm_drawImage_9__hOIIUIIIII(l_gc, l_bufferedImage, 0, 0, jgetf_width(jm_getBounds_0(l_bufferedImage)), jgetf_height(jm_getBounds_0(l_bufferedImage)), ji(jgetf_width(l_imageData) * l_columnIndex), ji(jgetf_height(l_imageData) * l_rowIndex), jgetf_width(l_imageData), jgetf_height(l_imageData))
            if (jexc != 0) {
    break
    }
            l_columnIndex = ji(l_columnIndex + 1)
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_dispose_0(l_gc)
        if (jexc != 0) {
    return 0
    }
        return l_bufferedImage
    return 0
    return 0
}
var jls_8d75f94d4451 int64 = 0

