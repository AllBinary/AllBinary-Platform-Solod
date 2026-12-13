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
// jfield ImageRotationUtil imageSwtRotationUtil features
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
    ImageRotationUtil__uset_imageSwtRotationUtil(this, ImageSwtRotationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageRotationUtil__uset_features(this, Features__s_getInstance_0())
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
func ImageRotationUtil__m_rotateImage_3__pOOI(this int64, p_originalImage int64, p_image int64, p_totalAngle int64) int64 {
    var l_originalImage int64 = p_originalImage
    _ = l_originalImage
    var l_image int64 = p_image
    _ = l_image
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
        var l_originalImage2 int64 = l_originalImage
        _ = l_originalImage2
        if jt(jm_isFeature_1__hU(ImageRotationUtil__uget_features(this), jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            if jt(jb(jm_getType_0(l_image) >= OpenGLESImage__sget_TYPE())) {
                var l_openGLESImage int64 = SwtOpenGLESImageBridge__s_getOpenGLESImage_1__hO__xImage(l_image)
                _ = l_openGLESImage
                if (jexc != 0) {
    return 0
    }
                jsetf_angle(jgetf_openGLESImageProperties(l_openGLESImage), l_totalAngle)
                return 0
            } else {
                PreLogUtil__s_put_3__hSOS(jr_concat(jr_concat(jr_concat(jr_literal(&jls_d7af8671aeb4, "OpenGL but image is: "), jr_strOf(l_image)), jr_literal(&jls_357ff1a76b8f, " type: ")), jr_strOfLong(jm_getType_0(l_image))), this, jr_literal(&jls_e6701838173b, "rotateImage"))
                if (jexc != 0) {
    return 0
    }
            }
        }
        var l_originalSwtImage int64 = (jm_getImage_0(l_originalImage2))
        _ = l_originalSwtImage
        if (jexc != 0) {
    return 0
    }
        var l_gc int64 = 0
        _ = l_gc
        var l_copySwtImage int64 = 0
        _ = l_copySwtImage
        if jt(jm_isMutable_0(l_image)) {
            var l_swtImage int64 = l_image
            _ = l_swtImage
            l_copySwtImage = jm_getImage_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
            l_gc = jm_getGc_0(l_swtImage)
            if (jexc != 0) {
    return 0
    }
            jm_rotateImage_4__hOOOI__xImage_Image_GC_int(ImageRotationUtil__uget_imageSwtRotationUtil(this), l_originalSwtImage, l_copySwtImage, l_gc, l_totalAngle)
            if (jexc != 0) {
    return 0
    }
        } else {
            PreLogUtil__s_put_3__hSOS(jr_concat(jr_literal(&jls_254020e2baf0, "No rotation for: "), jm_toString_0(l_image)), this, jr_literal(&jls_e6701838173b, "rotateImage"))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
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
var jls_d7af8671aeb4 int64 = 0
var jls_357ff1a76b8f int64 = 0
var jls_e6701838173b int64 = 0
var jls_254020e2baf0 int64 = 0

