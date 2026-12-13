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
// jpackage org.allbinary.animation.caption

// jclass CaptionAnimationHelper extends CaptionAnimationHelperBase
// jfield CaptionAnimationHelper timeHelper textAnimation captionAnimation animation
var CaptionAnimationHelper__sinit int64 = 0
func CaptionAnimationHelper__clinit() int64 {
    if (CaptionAnimationHelper__sinit != 0) {
        return 0
    }
    CaptionAnimationHelper__sinit = 1
    CaptionAnimationHelperBase__clinit()
    return 0
    return 0
}
func CaptionAnimationHelper__initFields(this int64) int64 {
    CaptionAnimationHelper__uset_timeHelper(this, TimeDelayHelper__new_1(620))
    if (jexc != 0) {
        return 0
    }
    CaptionAnimationHelper__uset_textAnimation(this, TextAnimation__new_2(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), AnimationBehavior__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CaptionAnimationHelper__uset_animation(this, jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CaptionAnimationHelper__init_5(this int64, p_captionAnimation int64, p_captionDx int64, p_captionDy int64, p_dx int64, p_dy int64) int64 {
    var l_captionAnimation int64 = p_captionAnimation
    _ = l_captionAnimation
    var l_captionDx int64 = p_captionDx
    _ = l_captionDx
    var l_captionDy int64 = p_captionDy
    _ = l_captionDy
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    CaptionAnimationHelperBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CaptionAnimationHelper__initFields(this)
        CaptionAnimationHelper__uset_captionAnimation(this, CaptionAnimation__new_6(l_captionAnimation, CaptionAnimationHelper__uget_textAnimation(this), l_captionDx, l_captionDy, l_dx, l_dy))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CaptionAnimationHelper__new_5(p_captionAnimation int64, p_captionDx int64, p_captionDy int64, p_dx int64, p_dy int64) int64 {
    CaptionAnimationHelper__clinit()
    var this int64 = jnew(jcid_CaptionAnimationHelper, jsize_CaptionAnimationHelper)
    _ = this
    CaptionAnimationHelper__init_5(this, p_captionAnimation, p_captionDx, p_captionDy, p_dx, p_dy)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CaptionAnimationHelper__m_isShowing_0(this int64) int64 {
        if jt(jb(CaptionAnimationHelper__uget_animation(this) == CaptionAnimationHelper__uget_captionAnimation(this))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func CaptionAnimationHelper__m_tick_0(this int64) int64 {
        if jt(jm_isTime_1__hL(CaptionAnimationHelper__uget_timeHelper(this), jgetf_startTime(GameTickTimeDelayHelperFactory__s_getInstance_0()))) {
            CaptionAnimationHelper__uset_animation(this, jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CaptionAnimationHelper__m_update_2__pSO(this int64, p_message int64, p_basicColor int64) int64 {
    var l_message int64 = p_message
    _ = l_message
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        jm_setBasicColorP_1__hO__xBasicColor(CaptionAnimationHelper__uget_textAnimation(this), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        jm_setText_1__hS(CaptionAnimationHelper__uget_textAnimation(this), l_message)
        if (jexc != 0) {
    return 0
    }
        CaptionAnimationHelper__uset_animation(this, CaptionAnimationHelper__uget_captionAnimation(this))
        jm_setStartTimeTNT_0(CaptionAnimationHelper__uget_timeHelper(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CaptionAnimationHelper__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(CaptionAnimationHelper__uget_animation(this), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

