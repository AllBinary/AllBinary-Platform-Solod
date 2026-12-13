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
// jpackage org.allbinary.game.score

// jclass Scoreable extends Object implements ScoreableInterface
// jfield Scoreable points
var Scoreable__sinit int64 = 0
var Scoreable__sv_ID int64 = 0
func Scoreable__sget_ID() int64 {
    Scoreable__clinit()
    return Scoreable__sv_ID
    return 0
}
func Scoreable__sset_ID(v int64) int64 {
    Scoreable__clinit()
    Scoreable__sv_ID = v
    return v
    return 0
}
func Scoreable__clinit() int64 {
    if (Scoreable__sinit != 0) {
        return 0
    }
    Scoreable__sinit = 1
    Object__clinit()
    Scoreable__sv_ID = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 3)
    return 0
    return 0
}
func Scoreable__initFields(this int64) int64 {
    return 0
    return 0
}
func Scoreable__init_1(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Scoreable__initFields(this)
        Scoreable__uset_points(this, l_points)
    return 0
    return 0
}
func Scoreable__new_1(p_points int64) int64 {
    Scoreable__clinit()
    var this int64 = jnew(jcid_Scoreable, jsize_Scoreable)
    _ = this
    Scoreable__init_1(this, p_points)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Scoreable__m_addPoints_1__pI(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        Scoreable__uset_points(this, ji(Scoreable__uget_points(this) + l_points))
    return 0
    return 0
}
func Scoreable__m_removePoints_1__pI(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        Scoreable__uset_points(this, ji(Scoreable__uget_points(this) - l_points))
    return 0
    return 0
}
func Scoreable__m_setPoints_1__pI(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
        Scoreable__uset_points(this, l_points)
    return 0
    return 0
}
func Scoreable__m_getPoints_0(this int64) int64 {
        return Scoreable__uget_points(this)
    return 0
    return 0
}

