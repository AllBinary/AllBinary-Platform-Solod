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
// jpackage org.allbinary.animation.image

// jclass ImageArrayBaseRotationAnimation extends RotationAnimation
// jfield ImageArrayBaseRotationAnimation imageModifierUtil originalImageArray imageArray currentImage totalFrames anchor
var ImageArrayBaseRotationAnimation__sinit int64 = 0
func ImageArrayBaseRotationAnimation__clinit() int64 {
    if (ImageArrayBaseRotationAnimation__sinit != 0) {
        return 0
    }
    ImageArrayBaseRotationAnimation__sinit = 1
    RotationAnimation__clinit()
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__initFields(this int64) int64 {
    ImageArrayBaseRotationAnimation__uset_imageModifierUtil(this, ImageModifierUtil__s_getInstanceOrCreate_0())
    if (jexc != 0) {
        return 0
    }
    ImageArrayBaseRotationAnimation__uset_imageArray(this, NullImage__sget_NULL_IMAGE_ARRAY())
    if (jexc != 0) {
        return 0
    }
    ImageArrayBaseRotationAnimation__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__init_3(this int64, p_originalImageArray int64, p_angleInfo int64, p_animationBehavior int64) int64 {
    var l_originalImageArray int64 = p_originalImageArray
    _ = l_originalImageArray
    var l_angleInfo int64 = p_angleInfo
    _ = l_angleInfo
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        RotationAnimation__init_3(this, l_angleInfo, CircularIndexUtil__s_createInstance_1__hI(jidiv(360, jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(l_angleInfo)))), l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        ImageArrayBaseRotationAnimation__initFields(this)
        ImageArrayBaseRotationAnimation__uset_originalImageArray(this, l_originalImageArray)
        jm_setImageArray_1__hU(this, jm_getImageArray_1__hA(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this), l_originalImageArray))
        if (jexc != 0) {
    return 0
    }
        ImageArrayBaseRotationAnimation__uset_currentImage(this, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), jm_getIndex_0(ImageArrayBaseRotationAnimation__uget_circularIndexUtil(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__new_3(p_originalImageArray int64, p_angleInfo int64, p_animationBehavior int64) int64 {
    ImageArrayBaseRotationAnimation__clinit()
    var this int64 = jnew(jcid_ImageArrayBaseRotationAnimation, jsize_ImageArrayBaseRotationAnimation)
    _ = this
    ImageArrayBaseRotationAnimation__init_3(this, p_originalImageArray, p_angleInfo, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageArrayBaseRotationAnimation__m_getAnimationSize_0(this int64) int64 {
        return jm_getSize_0(this)
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_setAlpha_1__pI(this int64, p_alpha int64) int64 {
    var l_alpha int64 = p_alpha
    _ = l_alpha
        if jt(jb(ImageArrayBaseRotationAnimation__uget_alphaP(this) != l_alpha)) {
            RotationAnimation__m_setAlpha_1__hI(this, l_alpha)
            if (jexc != 0) {
    return 0
    }
            jm_reset_0(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this))
            if (jexc != 0) {
    return 0
    }
            var l_index int64 = jm_getIndex_0(ImageArrayBaseRotationAnimation__uget_circularIndexUtil(this))
            _ = l_index
            if (jexc != 0) {
    return 0
    }
            jm_setAlpha_4__hOOIU(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this), jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index), jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index), l_index, ImageArrayBaseRotationAnimation__uget_alphaP(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_nextRotation_0(this int64) int64 {
        RotationAnimation__m_nextRotation_0(this)
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_getIndex_0(ImageArrayBaseRotationAnimation__uget_circularIndexUtil(this))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        jm_setAlpha_4__hOOIU(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this), jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index), jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index), l_index, ImageArrayBaseRotationAnimation__uget_alphaP(this))
        if (jexc != 0) {
    return 0
    }
        ImageArrayBaseRotationAnimation__uset_currentImage(this, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_previousRotation_0(this int64) int64 {
        RotationAnimation__m_previousRotation_0(this)
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_getIndex_0(ImageArrayBaseRotationAnimation__uget_circularIndexUtil(this))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        jm_setAlpha_4__hOOIU(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this), jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index), jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index), l_index, ImageArrayBaseRotationAnimation__uget_alphaP(this))
        if (jexc != 0) {
    return 0
    }
        ImageArrayBaseRotationAnimation__uset_currentImage(this, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_setFrame_1__pI(this int64, p_index2 int64) int64 {
    var l_index2 int64 = p_index2
    _ = l_index2
        RotationAnimation__m_setFrame_1__hI(this, l_index2)
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = jm_getIndex_0(ImageArrayBaseRotationAnimation__uget_circularIndexUtil(this))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        jm_setAlpha_4__hOOIU(ImageArrayBaseRotationAnimation__uget_imageModifierUtil(this), jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index), jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index), l_index, ImageArrayBaseRotationAnimation__uget_alphaP(this))
        if (jexc != 0) {
    return 0
    }
        ImageArrayBaseRotationAnimation__uset_currentImage(this, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_setSequence_1__pA(this int64, p_sequence int64) int64 {
    var l_sequence int64 = p_sequence
    _ = l_sequence
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_getSequence_0(this int64) int64 {
        return PrimitiveIntUtil__s_getArrayInstance_0()
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_setImageArray_1__pA(this int64, p_imageArray int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
        ImageArrayBaseRotationAnimation__uset_imageArray(this, l_imageArray)
        ImageArrayBaseRotationAnimation__uset_totalFrames(this, jr_alen(l_imageArray))
        ImageArrayBaseRotationAnimation__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(ImageArrayBaseRotationAnimation__uget_totalFrames(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_drawImage_4__hOIII(l_graphics, ImageArrayBaseRotationAnimation__uget_currentImage(this), l_x, l_y, ImageArrayBaseRotationAnimation__uget_anchor(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_close_0(this int64) int64 {
        var l_disposalUtil int64 = DisposalUtil__s_getInstance_0()
        _ = l_disposalUtil
        if (jexc != 0) {
    return 0
    }
        var l_size2 int64 = jr_alen(ImageArrayBaseRotationAnimation__uget_imageArray(this))
        _ = l_size2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75155 bool = true
_ = jfirst_N75155
            for {
                if (!jfirst_N75155) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75155 = false
                if (!jt(jb(l_index < l_size2))) {
                    break
                }
            jm_disposeImage_1__hO(l_disposalUtil, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(ImageArrayBaseRotationAnimation__uget_originalImageArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75324 bool = true
_ = jfirst_N75324
            for {
                if (!jfirst_N75324) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75324 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_disposeImage_1__hO(l_disposalUtil, jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_disposeImage_1__hO(l_disposalUtil, ImageArrayBaseRotationAnimation__uget_currentImage(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayBaseRotationAnimation__m_finalize_0(this int64) int64 {
        var l_disposalUtil int64 = DisposalUtil__s_getInstance_0()
        _ = l_disposalUtil
        if (jexc != 0) {
    return 0
    }
        var l_size2 int64 = jr_alen(ImageArrayBaseRotationAnimation__uget_imageArray(this))
        _ = l_size2
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75613 bool = true
_ = jfirst_N75613
            for {
                if (!jfirst_N75613) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75613 = false
                if (!jt(jb(l_index < l_size2))) {
                    break
                }
            jm_disposeImage_1__hO(l_disposalUtil, jr_aget(ImageArrayBaseRotationAnimation__uget_imageArray(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(ImageArrayBaseRotationAnimation__uget_originalImageArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75782 bool = true
_ = jfirst_N75782
            for {
                if (!jfirst_N75782) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75782 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_disposeImage_1__hO(l_disposalUtil, jr_aget(ImageArrayBaseRotationAnimation__uget_originalImageArray(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_disposeImage_1__hO(l_disposalUtil, ImageArrayBaseRotationAnimation__uget_currentImage(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

