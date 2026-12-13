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
// jpackage org.allbinary.media.image

// jclass ImageModifierUtil extends Object
// jfield ImageModifierUtil logUtil imageCopyUtil features
var ImageModifierUtil__sinit int64 = 0
var ImageModifierUtil__sv_instance int64 = 0
func ImageModifierUtil__sget_instance() int64 {
    ImageModifierUtil__clinit()
    return ImageModifierUtil__sv_instance
    return 0
}
func ImageModifierUtil__sset_instance(v int64) int64 {
    ImageModifierUtil__clinit()
    ImageModifierUtil__sv_instance = v
    return v
    return 0
}
func ImageModifierUtil__clinit() int64 {
    if (ImageModifierUtil__sinit != 0) {
        return 0
    }
    ImageModifierUtil__sinit = 1
    Object__clinit()
    ImageModifierUtil__sv_instance = ImageModifierUtil__new_0()
    return 0
    return 0
}
func ImageModifierUtil__initFields(this int64) int64 {
    ImageModifierUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageModifierUtil__uset_imageCopyUtil(this, ImageCopyUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageModifierUtil__uset_features(this, Features__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageModifierUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ImageModifierUtil__initFields(this)
    return 0
}
func ImageModifierUtil__new_0() int64 {
    ImageModifierUtil__clinit()
    var this int64 = jnew(jcid_ImageModifierUtil, jsize_ImageModifierUtil)
    _ = this
    ImageModifierUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageModifierUtil__s_getInstanceOrCreate_0() int64 {
    ImageModifierUtil__clinit()
        return ImageModifierUtil__sget_instance()
    return 0
    return 0
}
func ImageModifierUtil__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    return 0
    return 0
}
func ImageModifierUtil__m_setColor_4__pOOIO(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_basicColor int64) int64 {
    var l_unusedOriginalImage int64 = p_unusedOriginalImage
    _ = l_unusedOriginalImage
    var l_image int64 = p_image
    _ = l_image
    var l_imageIndex int64 = p_imageIndex
    _ = l_imageIndex
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        var l_newBufferedImage int64 = 0
        _ = l_newBufferedImage
        if jt(jm_isMutable_0(l_image)) {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        }
        var l_r int64 = jgetf_red(l_basicColor)
        _ = l_r
        var l_g int64 = jgetf_green(l_basicColor)
        _ = l_g
        var l_b int64 = jgetf_blue(l_basicColor)
        _ = l_b
        var l_width int64 = jm_getWidth_0(l_image)
        _ = l_width
        if (jexc != 0) {
    return 0
    }
        var l_height int64 = jm_getHeight_0(l_image)
        _ = l_height
        if (jexc != 0) {
    return 0
    }
        var l_imageData int64 = jm_getImageData_0(l_newBufferedImage)
        _ = l_imageData
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jgetf_depth(l_imageData) == 24)) {
            var l_rx int64 = 0
            _ = l_rx
            var l_gx int64 = 0
            _ = l_gx
            var l_bx int64 = 0
            _ = l_bx
            var l_index3 int64 = 0
            _ = l_index3
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N74832 bool = true
_ = jfirst_N74832
                for {
                    if (!jfirst_N74832) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N74832 = false
                    if (!jt(jb(l_index < l_width))) {
                        break
                    }
                {
                    var l_index2 int64 = 0
                _ = l_index2
                    var jfirst_N74840 bool = true
_ = jfirst_N74840
                    for {
                        if (!jfirst_N74840) {
                            l_index2 = ji(l_index2 + 1)
                        }
                        jfirst_N74840 = false
                        if (!jt(jb(l_index2 < l_height))) {
                            break
                        }
                    l_index3 = ji((ji(l_index2 * jgetf_bytesPerLine(l_imageData))) + (ji(l_index * 4)))
                    l_rx = jishl(((jr_aget(jgetf_data(l_imageData), l_index3) & 255)), 16)
                    if (jexc != 0) {
    break
    }
                    l_gx = jishl(((jr_aget(jgetf_data(l_imageData), ji(l_index3 + 1)) & 255)), 8)
                    if (jexc != 0) {
    break
    }
                    l_bx = ((jr_aget(jgetf_data(l_imageData), ji(l_index3 + 2)) & 255))
                    if (jexc != 0) {
    break
    }
                    if jt(jb(jt(jb(jt(jb(l_rx != 0)) || jt(jb(l_gx != 0)))) || jt(jb(l_bx != 0)))) {
                        jr_aset(jgetf_data(l_imageData), l_index3, jr_i8(l_r))
                        if (jexc != 0) {
    break
    }
                        jr_aset(jgetf_data(l_imageData), ji(l_index3 + 1), jr_i8(l_g))
                        if (jexc != 0) {
    break
    }
                        jr_aset(jgetf_data(l_imageData), ji(l_index3 + 2), jr_i8(l_b))
                        if (jexc != 0) {
    break
    }
                    }
                    }
                }
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ImageModifierUtil__m_changeColor_4__pOOIO(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_basicColor int64) int64 {
    var l_unusedOriginalImage int64 = p_unusedOriginalImage
    _ = l_unusedOriginalImage
    var l_image int64 = p_image
    _ = l_image
    var l_imageIndex int64 = p_imageIndex
    _ = l_imageIndex
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        if jt(jm_isFeature_1__hU(ImageModifierUtil__uget_features(this), jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            if jt(jb(jm_getType_0(l_image) >= OpenGLESImage__sget_TYPE())) {
                var l_openGLESImage int64 = SwtOpenGLESImageBridge__s_getOpenGLESImage_1__hO__xImage(l_image)
                _ = l_openGLESImage
                if (jexc != 0) {
    return 0
    }
                jsetf_imageProcessor(l_openGLESImage, ModifierOpenGLESImageProcessor__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
                jsetf_redf(jgetf_openGLESImageProperties(l_openGLESImage), jm_getRedComponent_0(l_basicColor))
                if (jexc != 0) {
    return 0
    }
                jsetf_greenf(jgetf_openGLESImageProperties(l_openGLESImage), jm_getGreenComponent_0(l_basicColor))
                if (jexc != 0) {
    return 0
    }
                jsetf_bluef(jgetf_openGLESImageProperties(l_openGLESImage), jm_getBlueComponent_0(l_basicColor))
                if (jexc != 0) {
    return 0
    }
                return 0
            }
        }
        var l_newBufferedImage int64 = 0
        _ = l_newBufferedImage
        if jt(jm_isMutable_0(l_image)) {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        }
        var l_MAX int64 = jd(255.0)
        _ = l_MAX
        var l_r int64 = jd2f(jd(jf((jd2f(jl2d(jgetf_red(l_basicColor))))) / jf(l_MAX)))
        _ = l_r
        var l_g int64 = jd2f(jd(jf((jd2f(jl2d(jgetf_green(l_basicColor))))) / jf(l_MAX)))
        _ = l_g
        var l_b int64 = jd2f(jd(jf((jd2f(jl2d(jgetf_blue(l_basicColor))))) / jf(l_MAX)))
        _ = l_b
        var l_rx int64 = 0
        _ = l_rx
        var l_gx int64 = 0
        _ = l_gx
        var l_bx int64 = 0
        _ = l_bx
        var l_imageData int64 = jm_getImageData_0(l_newBufferedImage)
        _ = l_imageData
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jgetf_depth(l_imageData) == 24)) {
            var l_size int64 = jr_alen(jgetf_data(l_imageData))
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N76827 bool = true
_ = jfirst_N76827
                for {
                    if (!jfirst_N76827) {
                        l_index = ji(l_index + 4)
                    }
                    jfirst_N76827 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_rx = jishl(((jr_aget(jgetf_data(l_imageData), l_index) & 255)), 16)
                if (jexc != 0) {
    break
    }
                l_gx = jishl(((jr_aget(jgetf_data(l_imageData), ji(l_index + 1)) & 255)), 8)
                if (jexc != 0) {
    break
    }
                l_bx = ((jr_aget(jgetf_data(l_imageData), ji(l_index + 2)) & 255))
                if (jexc != 0) {
    break
    }
                l_rx = jr_d2i(jd2f(jd(jf(l_rx) * jf(l_r))))
                l_gx = jr_d2i(jd2f(jd(jf(l_gx) * jf(l_g))))
                l_bx = jr_d2i(jd2f(jd(jf(l_bx) * jf(l_b))))
                jr_aset(jgetf_data(l_imageData), l_index, jr_i8(l_rx))
                if (jexc != 0) {
    break
    }
                jr_aset(jgetf_data(l_imageData), ji(l_index + 1), jr_i8(l_gx))
                if (jexc != 0) {
    break
    }
                jr_aset(jgetf_data(l_imageData), ji(l_index + 2), jr_i8(l_bx))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ImageModifierUtil__m_setAlpha_4__pOOII(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_alphaInt int64) int64 {
    var l_unusedOriginalImage int64 = p_unusedOriginalImage
    _ = l_unusedOriginalImage
    var l_image int64 = p_image
    _ = l_image
    var l_imageIndex int64 = p_imageIndex
    _ = l_imageIndex
    var l_alphaInt int64 = p_alphaInt
    _ = l_alphaInt
        if jt(jm_isFeature_1__hU(ImageModifierUtil__uget_features(this), jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            if jt(jb(jm_getType_0(l_image) >= OpenGLESImage__sget_TYPE())) {
                var l_openGLESImage int64 = SwtOpenGLESImageBridge__s_getOpenGLESImage_1__hO__xImage(l_image)
                _ = l_openGLESImage
                if (jexc != 0) {
    return 0
    }
                jsetf_imageProcessor(l_openGLESImage, ModifierOpenGLESImageProcessor__s_getInstance_0())
                if (jexc != 0) {
    return 0
    }
                jsetf_alphaf(jgetf_openGLESImageProperties(l_openGLESImage), jd2f(jd(jf((jd2f(jl2d(l_alphaInt)))) / jf(jd(255.0)))))
                return 0
            }
        }
        jm_setAlphaSWT_2__hOI__xImage_int(this, l_image, l_alphaInt)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageModifierUtil__m_setAlphaSWT_2__pOI(this int64, p_image int64, p_alphaInt int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_alphaInt int64 = p_alphaInt
    _ = l_alphaInt
        var l_alpha int64 = jr_i8(l_alphaInt)
        _ = l_alpha
        var l_newBufferedImage int64 = 0
        _ = l_newBufferedImage
        if jt(jm_isMutable_0(l_image)) {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        } else {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_newBufferedImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
        }
        jsetf_alpha(jm_getImageData_0(l_newBufferedImage), l_alpha)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageModifierUtil__m_getImageArray_1__pA(this int64, p_originalImageArray int64) int64 {
    var l_originalImageArray int64 = p_originalImageArray
    _ = l_originalImageArray
        for {
            var l_newImageArray int64 = jr_newArray(jr_alen(l_originalImageArray))
            _ = l_newImageArray
            if (jexc != 0) {
    break
    }
            var l_size int64 = jr_alen(l_newImageArray)
            _ = l_size
            var l_originalImage int64 = 0
            _ = l_originalImage
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N78590 bool = true
_ = jfirst_N78590
                for {
                    if (!jfirst_N78590) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N78590 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                l_originalImage = jr_aget(l_originalImageArray, l_index)
                if (jexc != 0) {
    break
    }
                var l_image int64 = jm_createImage_1__hO__xImage(ImageModifierUtil__uget_imageCopyUtil(this), l_originalImage)
                _ = l_image
                if (jexc != 0) {
    break
    }
                jr_aset(l_newImageArray, l_index, l_image)
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            return l_newImageArray
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_fb66a319e6f7, "getImageArray"), l_e)
            if (jexc != 0) {
    return 0
    }
            return l_originalImageArray
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageModifierUtil__m_handleImage_3__pAIO(this int64, p_imageArray int64, p_index int64, p_image int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_index int64 = p_index
    _ = l_index
    var l_image int64 = p_image
    _ = l_image
    return 0
    return 0
}
func ImageModifierUtil__m_reset_0(this int64) int64 {
    return 0
    return 0
}
var jls_fb66a319e6f7 int64 = 0

