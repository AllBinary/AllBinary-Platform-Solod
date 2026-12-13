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
// jpackage org.allbinary.game

// jclass GameStrings extends Object
// jfield GameStrings PROCESS_TICK ON_GAME_INITIALIZED UPDATESURFACE ON_SET_DISPLAYABLE UNPAUSE TOGGLE_MENU SET_GAME_OVER GAME_STATE SET_GAME_STATE STOP_GAME_CANVAS_RUNNABLE_INTERFACE
var GameStrings__sinit int64 = 0
var GameStrings__sv_instance int64 = 0
func GameStrings__sget_instance() int64 {
    GameStrings__clinit()
    return GameStrings__sv_instance
    return 0
}
func GameStrings__sset_instance(v int64) int64 {
    GameStrings__clinit()
    GameStrings__sv_instance = v
    return v
    return 0
}
func GameStrings__clinit() int64 {
    if (GameStrings__sinit != 0) {
        return 0
    }
    GameStrings__sinit = 1
    Object__clinit()
    GameStrings__sv_instance = GameStrings__new_0()
    return 0
    return 0
}
func GameStrings__initFields(this int64) int64 {
    GameStrings__uset_PROCESS_TICK(this, jr_literal(&jls_d8d1bb440a18, "processTick"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_ON_GAME_INITIALIZED(this, jr_literal(&jls_252f857ecd05, "onGameInitialized"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_UPDATESURFACE(this, jr_literal(&jls_9e9c14c2c11a, "updateSurface"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_ON_SET_DISPLAYABLE(this, jr_literal(&jls_c2e61d7c3983, "onSetDisplayable"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_UNPAUSE(this, jr_literal(&jls_13ec9811743a, "unPause"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_TOGGLE_MENU(this, jr_literal(&jls_e23cead3b6a0, "toggleMenu"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_SET_GAME_OVER(this, jr_literal(&jls_62b0aaba494f, "setGameOver"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_GAME_STATE(this, jr_literal(&jls_ad1676e891e4, "Game State: "))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_SET_GAME_STATE(this, jr_literal(&jls_2ece0b2bb3bd, "setGameState"))
    if (jexc != 0) {
        return 0
    }
    GameStrings__uset_STOP_GAME_CANVAS_RUNNABLE_INTERFACE(this, jr_literal(&jls_6354ffcc3541, "stopGameCanvasRunnableInterface"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameStrings__initFields(this)
    return 0
}
func GameStrings__new_0() int64 {
    GameStrings__clinit()
    var this int64 = jnew(jcid_GameStrings, jsize_GameStrings)
    _ = this
    GameStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameStrings__s_getInstance_0() int64 {
    GameStrings__clinit()
        return GameStrings__sget_instance()
    return 0
    return 0
}
var jls_d8d1bb440a18 int64 = 0
var jls_252f857ecd05 int64 = 0
var jls_9e9c14c2c11a int64 = 0
var jls_c2e61d7c3983 int64 = 0
var jls_13ec9811743a int64 = 0
var jls_e23cead3b6a0 int64 = 0
var jls_62b0aaba494f int64 = 0
var jls_ad1676e891e4 int64 = 0
var jls_2ece0b2bb3bd int64 = 0
var jls_6354ffcc3541 int64 = 0

