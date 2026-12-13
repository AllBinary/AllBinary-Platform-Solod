//
// AllBinary Open License Version 1
// Copyright (c) 2023 AllBinary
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

// jclass ImageJ2MEScaleUtil extends Object
var ImageJ2MEScaleUtil__sinit int64 = 0
var ImageJ2MEScaleUtil__sv_instance int64 = 0
func ImageJ2MEScaleUtil__sget_instance() int64 {
    ImageJ2MEScaleUtil__clinit()
    return ImageJ2MEScaleUtil__sv_instance
    return 0
}
func ImageJ2MEScaleUtil__sset_instance(v int64) int64 {
    ImageJ2MEScaleUtil__clinit()
    ImageJ2MEScaleUtil__sv_instance = v
    return v
    return 0
}
func ImageJ2MEScaleUtil__clinit() int64 {
    if (ImageJ2MEScaleUtil__sinit != 0) {
        return 0
    }
    ImageJ2MEScaleUtil__sinit = 1
    Object__clinit()
    ImageJ2MEScaleUtil__sv_instance = ImageJ2MEScaleUtil__new_0()
    return 0
    return 0
}
func ImageJ2MEScaleUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageJ2MEScaleUtil__s_getInstance_0() int64 {
    ImageJ2MEScaleUtil__clinit()
        return ImageJ2MEScaleUtil__sget_instance()
    return 0
    return 0
}
func ImageJ2MEScaleUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageJ2MEScaleUtil__initFields(this)
    return 0
    return 0
}
func ImageJ2MEScaleUtil__new_0() int64 {
    ImageJ2MEScaleUtil__clinit()
    var this int64 = jnew(jcid_ImageJ2MEScaleUtil, jsize_ImageJ2MEScaleUtil)
    _ = this
    ImageJ2MEScaleUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageJ2MEScaleUtil__m_scaleArray_3__pAII(this int64, p_images int64, p_width int64, p_height int64) int64 {
    var l_images int64 = p_images
    _ = l_images
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_scaledImages int64 = jr_newArray(jr_alen(l_images))
        _ = l_scaledImages
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = jr_alen(l_images)
        _ = l_index
            var jfirst_N70342 bool = true
_ = jfirst_N70342
            for {
                jfirst_N70342 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            jr_aset(l_scaledImages, l_index, jm_scale_3__hOII(this, jr_aget(l_images, l_index), l_width, l_height))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_scaledImages
    return 0
    return 0
}
func ImageJ2MEScaleUtil__m_scale_3__pOII(this int64, p_image int64, p_width int64, p_height int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_sourceWidth int64 = jm_getWidth_0(l_image)
        _ = l_sourceWidth
        if (jexc != 0) {
    return 0
    }
        var l_sourceHeight int64 = jm_getHeight_0(l_image)
        _ = l_sourceHeight
        if (jexc != 0) {
    return 0
    }
        var l_originalData int64 = jr_newArray(ji(jm_getWidth_0(l_image) * jm_getHeight_0(l_image)))
        _ = l_originalData
        if (jexc != 0) {
    return 0
    }
        jm_getRGB_7__hAIIIIII(l_image, l_originalData, 0, jm_getWidth_0(l_image), 0, 0, jm_getWidth_0(l_image), jm_getHeight_0(l_image))
        if (jexc != 0) {
    return 0
    }
        var l_scaledData int64 = jr_newArray(ji(l_width * l_height))
        _ = l_scaledData
        if (jexc != 0) {
    return 0
    }
        var l_heightRatioFactor int64 = jidiv((ji(8 * l_sourceHeight)), l_height)
        _ = l_heightRatioFactor
        var l_widthRatioFactor int64 = jidiv((ji(8 * l_sourceWidth)), l_width)
        _ = l_widthRatioFactor
        var l_scaledIndex int64 = ji(jr_alen(l_scaledData) - 1)
        _ = l_scaledIndex
        var l_dx int64 = 0
        _ = l_dx
        var l_dy int64 = 0
        _ = l_dy
        {
            var l_index int64 = l_height
        _ = l_index
            var jfirst_N71185 bool = true
_ = jfirst_N71185
            for {
                jfirst_N71185 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_dy = jishr((ji(l_index * l_heightRatioFactor)), 3)
            {
                var l_index2 int64 = l_width
            _ = l_index2
                var jfirst_N71244 bool = true
_ = jfirst_N71244
                for {
                    jfirst_N71244 = false
                    if (!jt(jb(jr_predec(&l_index2) >= 0))) {
                        break
                    }
                l_dx = jishr((ji(l_index2 * l_widthRatioFactor)), 3)
                jr_aset(l_scaledData, jr_postdec(&l_scaledIndex), jr_aget(l_originalData, ji((ji(l_sourceWidth * l_dy)) + l_dx)))
                if (jexc != 0) {
    break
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
        var l_scaledImage int64 = Image__s_createRGBImage_4__hAIIZ(l_scaledData, l_width, l_height, 1)
        _ = l_scaledImage
        if (jexc != 0) {
    return 0
    }
        return l_scaledImage
    return 0
    return 0
}

