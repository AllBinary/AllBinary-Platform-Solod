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

// jclass NoScoreable extends Scoreable
var NoScoreable__sinit int64 = 0
var NoScoreable__sv_SINGLETON int64 = 0
func NoScoreable__sget_SINGLETON() int64 {
    NoScoreable__clinit()
    return NoScoreable__sv_SINGLETON
    return 0
}
func NoScoreable__sset_SINGLETON(v int64) int64 {
    NoScoreable__clinit()
    NoScoreable__sv_SINGLETON = v
    return v
    return 0
}
func NoScoreable__clinit() int64 {
    if (NoScoreable__sinit != 0) {
        return 0
    }
    NoScoreable__sinit = 1
    Scoreable__clinit()
    NoScoreable__sv_SINGLETON = NoScoreable__new_0()
    return 0
    return 0
}
func NoScoreable__initFields(this int64) int64 {
    return 0
    return 0
}
func NoScoreable__s_getInstance_0() int64 {
    NoScoreable__clinit()
        return NoScoreable__sget_SINGLETON()
    return 0
    return 0
}
func NoScoreable__init_0(this int64) int64 {
        Scoreable__init_1(this, 0)
        if (jexc != 0) {
    return 0
    }
        NoScoreable__initFields(this)
    return 0
    return 0
}
func NoScoreable__new_0() int64 {
    NoScoreable__clinit()
    var this int64 = jnew(jcid_NoScoreable, jsize_NoScoreable)
    _ = this
    NoScoreable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoScoreable__m_addPoints_1__pI(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    return 0
    return 0
}
func NoScoreable__m_removePoints_1__pI(this int64, p_points int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    return 0
    return 0
}

