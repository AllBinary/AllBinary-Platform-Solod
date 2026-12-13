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
// jpackage org.allbinary.animation.special

// jclass TitleAnimation extends SpecialAnimation
// jfield TitleAnimation systemWrapper deltaX deltaY deltaZ basicColorArray dxArray dyArray widthP animationInterfaceArray sizeP y lastFrameStartTime displayInfoSingleton CLEAR_COLOR
var TitleAnimation__sinit int64 = 0
func TitleAnimation__clinit() int64 {
    if (TitleAnimation__sinit != 0) {
        return 0
    }
    TitleAnimation__sinit = 1
    SpecialAnimation__clinit()
    return 0
    return 0
}
func TitleAnimation__initFields(this int64) int64 {
    TitleAnimation__uset_systemWrapper(this, ABSystemWrapper__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TitleAnimation__uset_displayInfoSingleton(this, DisplayInfoSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    TitleAnimation__uset_CLEAR_COLOR(this, jgetf_CLEAR_COLOR(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TitleAnimation__s_createAnimation_6__pAAAAII(p_animationInterfaceArray int64, p_basicColorArray int64, p_dxArray int64, p_dyArray int64, p_y int64, p_width int64) int64 {
    TitleAnimation__clinit()
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
    var l_basicColorArray int64 = p_basicColorArray
    _ = l_basicColorArray
    var l_dxArray int64 = p_dxArray
    _ = l_dxArray
    var l_dyArray int64 = p_dyArray
    _ = l_dyArray
    var l_y int64 = p_y
    _ = l_y
    var l_width int64 = p_width
    _ = l_width
        return TitleAnimation__new_7(l_animationInterfaceArray, l_basicColorArray, l_dxArray, l_dyArray, l_y, l_width, IndexedAnimationBehavior__new_2(1, 250))
    return 0
    return 0
}
func TitleAnimation__init_7(this int64, p_animationInterfaceArray int64, p_basicColorArray int64, p_dxArray int64, p_dyArray int64, p_y int64, p_width int64, p_animationBehavior int64) int64 {
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
    var l_basicColorArray int64 = p_basicColorArray
    _ = l_basicColorArray
    var l_dxArray int64 = p_dxArray
    _ = l_dxArray
    var l_dyArray int64 = p_dyArray
    _ = l_dyArray
    var l_y int64 = p_y
    _ = l_y
    var l_width int64 = p_width
    _ = l_width
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        SpecialAnimation__init_1(this, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        TitleAnimation__initFields(this)
        TitleAnimation__uset_lastFrameStartTime(this, jm_currentTimeMillis_0(TitleAnimation__uget_systemWrapper(this)))
        if (jexc != 0) {
    return 0
    }
        TitleAnimation__uset_animationInterfaceArray(this, l_animationInterfaceArray)
        TitleAnimation__uset_sizeP(this, jr_alen(TitleAnimation__uget_animationInterfaceArray(this)))
        TitleAnimation__uset_basicColorArray(this, l_basicColorArray)
        TitleAnimation__uset_dxArray(this, l_dxArray)
        TitleAnimation__uset_dyArray(this, l_dyArray)
        TitleAnimation__uset_y(this, l_y)
        TitleAnimation__uset_widthP(this, l_width)
        jm_reset_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__new_7(p_animationInterfaceArray int64, p_basicColorArray int64, p_dxArray int64, p_dyArray int64, p_y int64, p_width int64, p_animationBehavior int64) int64 {
    TitleAnimation__clinit()
    var this int64 = jnew(jcid_TitleAnimation, jsize_TitleAnimation)
    _ = this
    TitleAnimation__init_7(this, p_animationInterfaceArray, p_basicColorArray, p_dxArray, p_dyArray, p_y, p_width, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TitleAnimation__m_nextFrame_0(this int64) int64 {
        var l_currentTime int64 = jm_currentTimeMillis_0(TitleAnimation__uget_systemWrapper(this))
        _ = l_currentTime
        if (jexc != 0) {
    return 0
    }
        var l_totalTimeElapsed int64 = jlsub(l_currentTime, TitleAnimation__uget_lastFrameStartTime(this))
        _ = l_totalTimeElapsed
        var l_indexedAnimationBehavior int64 = jm_getAnimationBehavior_0(this)
        _ = l_indexedAnimationBehavior
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_totalTimeElapsed > jgetf_frameDelayTime(l_indexedAnimationBehavior))) {
            jm_previousFrame_0(this)
            if (jexc != 0) {
    return 0
    }
            TitleAnimation__uset_lastFrameStartTime(this, l_currentTime)
        }
        if jt(jb(jm_getFrame_0(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), 0)) == 0)) {
            jsetf_loopIndex(l_indexedAnimationBehavior, ji(jgetf_loopIndex(l_indexedAnimationBehavior) + 1))
        }
    return 0
    return 0
}
func TitleAnimation__m_isComplete_0(this int64) int64 {
        var l_indexedAnimationBehavior int64 = jm_getAnimationBehavior_0(this)
        _ = l_indexedAnimationBehavior
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jt(jb(jgetf_loopTotal(l_indexedAnimationBehavior) == (-1))) || jt(jb(jgetf_loopIndex(l_indexedAnimationBehavior) < jgetf_loopTotal(l_indexedAnimationBehavior))))) || jt(jb(jm_getFrame_0(this) != 0)))) {
            return 0
        } else {
            return 1
        }
    return 0
    return 0
}
func TitleAnimation__m_setSequence_1__pA(this int64, p_sequence int64) int64 {
    var l_sequence int64 = p_sequence
    _ = l_sequence
    return 0
    return 0
}
func TitleAnimation__m_getSequence_0(this int64) int64 {
        return PrimitiveIntUtil__s_getArrayInstance_0()
    return 0
    return 0
}
func TitleAnimation__m_getSize_0(this int64) int64 {
        return jm_getSize_0(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), 0))
    return 0
    return 0
}
func TitleAnimation__m_getFrame_0(this int64) int64 {
        return jm_getFrame_0(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), 0))
    return 0
    return 0
}
func TitleAnimation__m_setFrame_1__pI(this int64, p_frame int64) int64 {
    var l_frame int64 = p_frame
    _ = l_frame
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71363 bool = true
_ = jfirst_N71363
            for {
                if (!jfirst_N71363) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71363 = false
                if (!jt(jb(l_index < TitleAnimation__uget_sizeP(this)))) {
                    break
                }
            jm_setFrame_1__hI(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), l_index), l_frame)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__m_setLastFrame_0(this int64) int64 {
        jm_setFrame_1__hI(this, ji(jm_getSize_0(this) - 1))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__m_reset_0(this int64) int64 {
        jm_setLastFrame_0(this)
        if (jexc != 0) {
    return 0
    }
        var l_indexedAnimationBehavior int64 = (jm_getAnimationBehavior_0(this))
        _ = l_indexedAnimationBehavior
        if (jexc != 0) {
    return 0
    }
        jm_reset_0(l_indexedAnimationBehavior)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__m_previousFrame_0(this int64) int64 {
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N71755 bool = true
_ = jfirst_N71755
            for {
                if (!jfirst_N71755) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N71755 = false
                if (!jt(jb(l_index < TitleAnimation__uget_sizeP(this)))) {
                    break
                }
            jm_previousFrame_0(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__m_paintFrameXY_4__pOIII(this int64, p_graphics int64, p_frame int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_frame int64 = p_frame
    _ = l_frame
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_setFrame_1__hI(this, l_frame)
        if (jexc != 0) {
    return 0
    }
        jm_paintXY_3__hOII__xGraphics_int_int(this, l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TitleAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_ax int64, p_ay int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_ax int64 = p_ax
    _ = l_ax
    var l_ay int64 = p_ay
    _ = l_ay
        var l_x int64 = 0
        _ = l_x
        if jt(jb(TitleAnimation__uget_widthP(this) != Integer__sget_MIN_VALUE())) {
            l_x = (jidiv((ji(jm_getLastWidth_0(TitleAnimation__uget_displayInfoSingleton(this)) - TitleAnimation__uget_widthP(this))), 2))
            if (jexc != 0) {
    return 0
    }
        }
        var l_deltaX int64 = 0
        _ = l_deltaX
        var l_deltaY int64 = 0
        _ = l_deltaY
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72338 bool = true
_ = jfirst_N72338
            for {
                if (!jfirst_N72338) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72338 = false
                if (!jt(jb(l_index < TitleAnimation__uget_sizeP(this)))) {
                    break
                }
            l_deltaX = ji(jr_aget(TitleAnimation__uget_dxArray(this), l_index) + l_x)
            if (jexc != 0) {
    break
    }
            l_deltaY = ji(jr_aget(TitleAnimation__uget_dyArray(this), l_index) + TitleAnimation__uget_y(this))
            if (jexc != 0) {
    break
    }
            if jt(jb(jr_aget(TitleAnimation__uget_basicColorArray(this), l_index) != TitleAnimation__uget_CLEAR_COLOR(this))) {
                jm_setBasicColorP_2__hOO(TitleAnimation__uget_basicSetColorUtil(this), l_graphics, jr_aget(TitleAnimation__uget_basicColorArray(this), l_index))
                if (jexc != 0) {
    break
    }
            }
            jm_paintXY_3__hOII__xGraphics_int_int(jr_aget(TitleAnimation__uget_animationInterfaceArray(this), l_index), l_graphics, l_deltaX, l_deltaY)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

