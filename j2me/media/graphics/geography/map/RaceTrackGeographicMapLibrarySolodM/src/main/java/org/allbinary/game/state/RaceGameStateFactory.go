// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.game.state

// jclass RaceGameStateFactory extends Object
// jfield RaceGameStateFactory START_GAME_STATE YELLOW_LIGHT_GAME_STATE RED_LIGHT_GAME_STATE
var RaceGameStateFactory__sinit int64 = 0
var RaceGameStateFactory__sv_instance int64 = 0
func RaceGameStateFactory__sget_instance() int64 {
    RaceGameStateFactory__clinit()
    return RaceGameStateFactory__sv_instance
    return 0
}
func RaceGameStateFactory__sset_instance(v int64) int64 {
    RaceGameStateFactory__clinit()
    RaceGameStateFactory__sv_instance = v
    return v
    return 0
}
func RaceGameStateFactory__clinit() int64 {
    if (RaceGameStateFactory__sinit != 0) {
        return 0
    }
    RaceGameStateFactory__sinit = 1
    Object__clinit()
    RaceGameStateFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func RaceGameStateFactory__initFields(this int64) int64 {
    RaceGameStateFactory__uset_START_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_40d26552876e, "START_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    RaceGameStateFactory__uset_YELLOW_LIGHT_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_6ee2e9774505, "YELLOW_LIGHT_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    RaceGameStateFactory__uset_RED_LIGHT_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_0e6870fa7f38, "RED_LIGHT_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RaceGameStateFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RaceGameStateFactory__initFields(this)
    return 0
}
func RaceGameStateFactory__new_0() int64 {
    RaceGameStateFactory__clinit()
    var this int64 = jnew(jcid_RaceGameStateFactory, jsize_RaceGameStateFactory)
    _ = this
    RaceGameStateFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceGameStateFactory__s_getInstance_0() int64 {
    RaceGameStateFactory__clinit()
        if jt(jb(RaceGameStateFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            RaceGameStateFactory__sset_instance(RaceGameStateFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return RaceGameStateFactory__sget_instance()
    return 0
    return 0
}
var jls_40d26552876e int64 = 0
var jls_6ee2e9774505 int64 = 0
var jls_0e6870fa7f38 int64 = 0

