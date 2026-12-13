// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.graphics.displayable

// jclass GameTickDisplayInfoSingleton extends Object
// jfield GameTickDisplayInfoSingleton displayInfoSingleton lastWidth lastHeight lastHalfWidth lastHalfHeight
var GameTickDisplayInfoSingleton__sinit int64 = 0
var GameTickDisplayInfoSingleton__sv_instance int64 = 0
func GameTickDisplayInfoSingleton__sget_instance() int64 {
    GameTickDisplayInfoSingleton__clinit()
    return GameTickDisplayInfoSingleton__sv_instance
    return 0
}
func GameTickDisplayInfoSingleton__sset_instance(v int64) int64 {
    GameTickDisplayInfoSingleton__clinit()
    GameTickDisplayInfoSingleton__sv_instance = v
    return v
    return 0
}
func GameTickDisplayInfoSingleton__clinit() int64 {
    if (GameTickDisplayInfoSingleton__sinit != 0) {
        return 0
    }
    GameTickDisplayInfoSingleton__sinit = 1
    Object__clinit()
    GameTickDisplayInfoSingleton__sv_instance = GameTickDisplayInfoSingleton__new_0()
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__initFields(this int64) int64 {
    GameTickDisplayInfoSingleton__uset_displayInfoSingleton(this, DisplayInfoSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameTickDisplayInfoSingleton__uset_lastWidth(this, jm_getLastWidth_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
    if (jexc != 0) {
        return 0
    }
    GameTickDisplayInfoSingleton__uset_lastHeight(this, jm_getLastHeight_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
    if (jexc != 0) {
        return 0
    }
    GameTickDisplayInfoSingleton__uset_lastHalfWidth(this, jm_getLastHalfWidth_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
    if (jexc != 0) {
        return 0
    }
    GameTickDisplayInfoSingleton__uset_lastHalfHeight(this, jm_getLastHalfHeight_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameTickDisplayInfoSingleton__initFields(this)
    return 0
}
func GameTickDisplayInfoSingleton__new_0() int64 {
    GameTickDisplayInfoSingleton__clinit()
    var this int64 = jnew(jcid_GameTickDisplayInfoSingleton, jsize_GameTickDisplayInfoSingleton)
    _ = this
    GameTickDisplayInfoSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameTickDisplayInfoSingleton__s_getInstance_0() int64 {
    GameTickDisplayInfoSingleton__clinit()
        return GameTickDisplayInfoSingleton__sget_instance()
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__m_update_0(this int64) int64 {
        GameTickDisplayInfoSingleton__uset_lastWidth(this, jm_getLastWidth_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
        if (jexc != 0) {
    return 0
    }
        GameTickDisplayInfoSingleton__uset_lastHeight(this, jm_getLastHeight_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
        if (jexc != 0) {
    return 0
    }
        GameTickDisplayInfoSingleton__uset_lastHalfWidth(this, jm_getLastHalfWidth_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
        if (jexc != 0) {
    return 0
    }
        GameTickDisplayInfoSingleton__uset_lastHalfHeight(this, jm_getLastHalfHeight_0(GameTickDisplayInfoSingleton__uget_displayInfoSingleton(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__m_getLastWidth_0(this int64) int64 {
        return GameTickDisplayInfoSingleton__uget_lastWidth(this)
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__m_getLastHeight_0(this int64) int64 {
        return GameTickDisplayInfoSingleton__uget_lastHeight(this)
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__m_getLastHalfWidth_0(this int64) int64 {
        return GameTickDisplayInfoSingleton__uget_lastHalfWidth(this)
    return 0
    return 0
}
func GameTickDisplayInfoSingleton__m_getLastHalfHeight_0(this int64) int64 {
        return GameTickDisplayInfoSingleton__uget_lastHalfHeight(this)
    return 0
    return 0
}

