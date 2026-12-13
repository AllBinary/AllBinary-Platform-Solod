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

// jclass ImageArrayAnimation extends IndexedAnimation
// jfield ImageArrayAnimation imageArray totalFrames circularIndexUtil anchor
var ImageArrayAnimation__sinit int64 = 0
func ImageArrayAnimation__clinit() int64 {
    if (ImageArrayAnimation__sinit != 0) {
        return 0
    }
    ImageArrayAnimation__sinit = 1
    IndexedAnimation__clinit()
    return 0
    return 0
}
func ImageArrayAnimation__initFields(this int64) int64 {
    ImageArrayAnimation__uset_imageArray(this, NullImage__sget_NULL_IMAGE_ARRAY())
    if (jexc != 0) {
        return 0
    }
    ImageArrayAnimation__uset_circularIndexUtil(this, CircularIndexUtil__sget_NULL_CIRCULAR_INDEX_UTIL())
    if (jexc != 0) {
        return 0
    }
    ImageArrayAnimation__uset_anchor(this, Anchor__sget_TOP_LEFT())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__init_2(this int64, p_imageArray int64, p_animationBehavior int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        IndexedAnimation__init_1(this, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        ImageArrayAnimation__initFields(this)
        jm_setImageArray_1__hA(this, l_imageArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__new_2(p_imageArray int64, p_animationBehavior int64) int64 {
    ImageArrayAnimation__clinit()
    var this int64 = jnew(jcid_ImageArrayAnimation, jsize_ImageArrayAnimation)
    _ = this
    ImageArrayAnimation__init_2(this, p_imageArray, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageArrayAnimation__m_getAnimationSize_0(this int64) int64 {
        return jm_getSize_0(this)
    return 0
    return 0
}
func ImageArrayAnimation__m_nextFrame_0(this int64) int64 {
        jm_next_0(ImageArrayAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__m_previousFrame_0(this int64) int64 {
        jm_previous_0(ImageArrayAnimation__uget_circularIndexUtil(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__m_setFrame_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        jm_setIndex_1__hI(ImageArrayAnimation__uget_circularIndexUtil(this), l_index)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__m_getFrame_0(this int64) int64 {
        return jm_getIndex_0(ImageArrayAnimation__uget_circularIndexUtil(this))
    return 0
    return 0
}
func ImageArrayAnimation__m_getSize_0(this int64) int64 {
        return ImageArrayAnimation__uget_totalFrames(this)
    return 0
    return 0
}
func ImageArrayAnimation__m_setSequence_1__pA(this int64, p_sequence int64) int64 {
    var l_sequence int64 = p_sequence
    _ = l_sequence
    return 0
    return 0
}
func ImageArrayAnimation__m_getSequence_0(this int64) int64 {
        return PrimitiveIntUtil__s_getArrayInstance_0()
    return 0
    return 0
}
func ImageArrayAnimation__m_getImage_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        return jr_aget(ImageArrayAnimation__uget_imageArray(this), l_index)
    return 0
    return 0
}
func ImageArrayAnimation__m_getImageArray_0(this int64) int64 {
        return ImageArrayAnimation__uget_imageArray(this)
    return 0
    return 0
}
func ImageArrayAnimation__m_setImageArray_1__pA(this int64, p_imageArray int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
        ImageArrayAnimation__uset_imageArray(this, l_imageArray)
        ImageArrayAnimation__uset_totalFrames(this, jr_alen(l_imageArray))
        ImageArrayAnimation__uset_circularIndexUtil(this, CircularIndexUtil__s_createInstance_1__hI(ImageArrayAnimation__uget_totalFrames(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageArrayAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_drawImage_4__hOIII(l_graphics, jr_aget(ImageArrayAnimation__uget_imageArray(this), jm_getIndex_0(ImageArrayAnimation__uget_circularIndexUtil(this))), l_x, l_y, ImageArrayAnimation__uget_anchor(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

