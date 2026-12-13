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

// jclass ImageToRotationImageArrayUtil extends Object
var ImageToRotationImageArrayUtil__sinit int64 = 0
var ImageToRotationImageArrayUtil__sv_instance int64 = 0
func ImageToRotationImageArrayUtil__sget_instance() int64 {
    ImageToRotationImageArrayUtil__clinit()
    return ImageToRotationImageArrayUtil__sv_instance
    return 0
}
func ImageToRotationImageArrayUtil__sset_instance(v int64) int64 {
    ImageToRotationImageArrayUtil__clinit()
    ImageToRotationImageArrayUtil__sv_instance = v
    return v
    return 0
}
func ImageToRotationImageArrayUtil__clinit() int64 {
    if (ImageToRotationImageArrayUtil__sinit != 0) {
        return 0
    }
    ImageToRotationImageArrayUtil__sinit = 1
    Object__clinit()
    ImageToRotationImageArrayUtil__sv_instance = ImageToRotationImageArrayUtil__new_0()
    return 0
    return 0
}
func ImageToRotationImageArrayUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageToRotationImageArrayUtil__s_getInstance_0() int64 {
    ImageToRotationImageArrayUtil__clinit()
        return ImageToRotationImageArrayUtil__sget_instance()
    return 0
    return 0
}
func ImageToRotationImageArrayUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageToRotationImageArrayUtil__initFields(this)
    return 0
    return 0
}
func ImageToRotationImageArrayUtil__new_0() int64 {
    ImageToRotationImageArrayUtil__clinit()
    var this int64 = jnew(jcid_ImageToRotationImageArrayUtil, jsize_ImageToRotationImageArrayUtil)
    _ = this
    ImageToRotationImageArrayUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageToRotationImageArrayUtil__m_generate_3__pOII(this int64, p_image int64, p_angleIncrement int64, p_totalAngle int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_angleIncrement int64 = p_angleIncrement
    _ = l_angleIncrement
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        var l_imageRotationUtil int64 = ImageRotationUtil__s_getInstance_0()
        _ = l_imageRotationUtil
        if (jexc != 0) {
    return 0
    }
        var l_totalFrames int64 = jidiv(l_totalAngle, l_angleIncrement)
        _ = l_totalFrames
        var l_imageArray int64 = jr_newArray(l_totalFrames)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_imageArray, 0, l_image)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 1
        _ = l_index
            var jfirst_N70842 bool = true
_ = jfirst_N70842
            for {
                if (!jfirst_N70842) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N70842 = false
                if (!jt(jb(l_index < l_totalFrames))) {
                    break
                }
            jr_aset(l_imageArray, l_index, jm_createRotatedImage_2__hOI__xImage_int(l_imageRotationUtil, l_image, ji(l_index * l_angleIncrement)))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_imageArray
    return 0
    return 0
}

