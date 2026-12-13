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
// jpackage org.allbinary.graphics.form

// jclass LockablePaintable extends ItemPaintable
// jfield LockablePaintable animation lockedIndex
var LockablePaintable__sinit int64 = 0
func LockablePaintable__clinit() int64 {
    if (LockablePaintable__sinit != 0) {
        return 0
    }
    LockablePaintable__sinit = 1
    ItemPaintable__clinit()
    return 0
    return 0
}
func LockablePaintable__initFields(this int64) int64 {
    LockablePaintable__uset_animation(this, jm_getInstance_1__hI(jm_get_1__hS(FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0(), jgetf_LOCKED_DEMO_GAME_FEATURE_RESOURCE(LockedResources__s_getInstance_0())), 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LockablePaintable__init_1(this int64, p_lockedIndex int64) int64 {
    var l_lockedIndex int64 = p_lockedIndex
    _ = l_lockedIndex
    ItemPaintable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LockablePaintable__initFields(this)
        LockablePaintable__uset_lockedIndex(this, l_lockedIndex)
    return 0
    return 0
}
func LockablePaintable__new_1(p_lockedIndex int64) int64 {
    LockablePaintable__clinit()
    var this int64 = jnew(jcid_LockablePaintable, jsize_LockablePaintable)
    _ = this
    LockablePaintable__init_1(this, p_lockedIndex)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LockablePaintable__m_paint_4__pOIII(this int64, p_graphics int64, p_currentIndex int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_currentIndex int64 = p_currentIndex
    _ = l_currentIndex
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        if jt(jb(jt(jm_isLocked_0(LockedUtil__s_getInstance_0())) && jt(jb(l_currentIndex >= jm_getLockedIndex_0(this))))) {
            jm_paintXY_3__hOII__xGraphics_int_int(jm_getAnimation_0(this), l_graphics, l_x, l_y)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LockablePaintable__m_getLockedIndex_0(this int64) int64 {
        return LockablePaintable__uget_lockedIndex(this)
    return 0
    return 0
}
func LockablePaintable__m_getAnimation_0(this int64) int64 {
        return LockablePaintable__uget_animation(this)
    return 0
    return 0
}

