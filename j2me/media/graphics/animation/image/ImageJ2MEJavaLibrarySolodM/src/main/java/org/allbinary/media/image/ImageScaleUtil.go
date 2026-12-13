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
        return l_originalImage
    return 0
    return 0
}

