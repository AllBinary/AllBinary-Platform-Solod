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

// jclass ImageRotationUtil extends Object
// jfield ImageRotationUtil anchor
var ImageRotationUtil__sinit int64 = 0
var ImageRotationUtil__sv_instance int64 = 0
func ImageRotationUtil__sget_instance() int64 {
    ImageRotationUtil__clinit()
    return ImageRotationUtil__sv_instance
    return 0
}
func ImageRotationUtil__sset_instance(v int64) int64 {
    ImageRotationUtil__clinit()
    ImageRotationUtil__sv_instance = v
    return v
    return 0
}
func ImageRotationUtil__clinit() int64 {
    if (ImageRotationUtil__sinit != 0) {
        return 0
    }
    ImageRotationUtil__sinit = 1
    Object__clinit()
    ImageRotationUtil__sv_instance = ImageRotationUtil__new_0()
    return 0
    return 0
}
func ImageRotationUtil__initFields(this int64) int64 {
    ImageRotationUtil__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageRotationUtil__s_getInstance_0() int64 {
    ImageRotationUtil__clinit()
        return ImageRotationUtil__sget_instance()
    return 0
    return 0
}
func ImageRotationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageRotationUtil__initFields(this)
    return 0
    return 0
}
func ImageRotationUtil__new_0() int64 {
    ImageRotationUtil__clinit()
    var this int64 = jnew(jcid_ImageRotationUtil, jsize_ImageRotationUtil)
    _ = this
    ImageRotationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageRotationUtil__m_createRotatedImage_2__pOI(this int64, p_originalImage int64, p_rotationInDegrees int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_rotationInDegrees int64 = p_rotationInDegrees
    _ = l_rotationInDegrees
        return l_originalImage
    return 0
    return 0
}

