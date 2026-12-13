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
// jpackage org.allbinary.game.configuration.persistance

// jclass GameDifficultyFactory extends Object
// jfield GameDifficultyFactory level
var GameDifficultyFactory__sinit int64 = 0
var GameDifficultyFactory__sv_instance int64 = 0
func GameDifficultyFactory__sget_instance() int64 {
    GameDifficultyFactory__clinit()
    return GameDifficultyFactory__sv_instance
    return 0
}
func GameDifficultyFactory__sset_instance(v int64) int64 {
    GameDifficultyFactory__clinit()
    GameDifficultyFactory__sv_instance = v
    return v
    return 0
}
func GameDifficultyFactory__clinit() int64 {
    if (GameDifficultyFactory__sinit != 0) {
        return 0
    }
    GameDifficultyFactory__sinit = 1
    Object__clinit()
    GameDifficultyFactory__sv_instance = GameDifficultyFactory__new_0()
    return 0
    return 0
}
func GameDifficultyFactory__initFields(this int64) int64 {
    GameDifficultyFactory__uset_level(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameDifficultyFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameDifficultyFactory__initFields(this)
    return 0
}
func GameDifficultyFactory__new_0() int64 {
    GameDifficultyFactory__clinit()
    var this int64 = jnew(jcid_GameDifficultyFactory, jsize_GameDifficultyFactory)
    _ = this
    GameDifficultyFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameDifficultyFactory__s_getInstance_0() int64 {
    GameDifficultyFactory__clinit()
        return GameDifficultyFactory__sget_instance()
    return 0
    return 0
}
func GameDifficultyFactory__m_setLevel_1__pI(this int64, p_level int64) int64 {
    var l_level int64 = p_level
    _ = l_level
        GameDifficultyFactory__uset_level(this, l_level)
    return 0
    return 0
}
func GameDifficultyFactory__m_getLevel_0(this int64) int64 {
        return GameDifficultyFactory__uget_level(this)
    return 0
    return 0
}

