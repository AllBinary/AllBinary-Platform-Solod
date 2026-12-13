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
// jpackage org.allbinary.game.displayable.canvas

// jclass PreGameLockablePaintable extends LockablePaintable
// jfield PreGameLockablePaintable halfWidth paintableForm
var PreGameLockablePaintable__sinit int64 = 0
func PreGameLockablePaintable__clinit() int64 {
    if (PreGameLockablePaintable__sinit != 0) {
        return 0
    }
    PreGameLockablePaintable__sinit = 1
    LockablePaintable__clinit()
    return 0
    return 0
}
func PreGameLockablePaintable__initFields(this int64) int64 {
    return 0
    return 0
}
func PreGameLockablePaintable__init_2(this int64, p_paintableForm int64, p_lockedIndex int64) int64 {
    var l_paintableForm int64 = p_paintableForm
    _ = l_paintableForm
    var l_lockedIndex int64 = p_lockedIndex
    _ = l_lockedIndex
        LockablePaintable__init_1(this, l_lockedIndex)
        if (jexc != 0) {
    return 0
    }
        PreGameLockablePaintable__initFields(this)
        PreGameLockablePaintable__uset_paintableForm(this, l_paintableForm)
        PreGameLockablePaintable__uset_halfWidth(this, jidiv(jm_getWidth_0(jm_getWithKey_1__hS(GameFeatureImageCacheFactory__s_getInstance_0(), jgetf_LOCKED_DEMO_GAME_FEATURE_RESOURCE(LockedResources__s_getInstance_0()))), 2))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PreGameLockablePaintable__new_2(p_paintableForm int64, p_lockedIndex int64) int64 {
    PreGameLockablePaintable__clinit()
    var this int64 = jnew(jcid_PreGameLockablePaintable, jsize_PreGameLockablePaintable)
    _ = this
    PreGameLockablePaintable__init_2(this, p_paintableForm, p_lockedIndex)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PreGameLockablePaintable__m_paint_4__pOIII(this int64, p_graphics int64, p_currentIndex int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_currentIndex int64 = p_currentIndex
    _ = l_currentIndex
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        if jt(jb(jt(jm_isLocked_0(LockedUtil__s_getInstance_0())) && jt(jb(jm_getSelectedIndex_0(jm_getPaintableForm_0(this)) >= jm_getLockedIndex_0(this))))) {
            jm_paintXY_3__hOII__xGraphics_int_int(jm_getAnimation_0(this), l_graphics, ji(jm_getDx_0(jm_getPaintableForm_0(this)) - PreGameLockablePaintable__uget_halfWidth(this)), ji(jm_getDy_0(jm_getPaintableForm_0(this)) + 34))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PreGameLockablePaintable__m_getPaintableForm_0(this int64) int64 {
        return PreGameLockablePaintable__uget_paintableForm(this)
    return 0
    return 0
}

