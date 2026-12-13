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

// jclass IntermissionFactory extends Object
// jfield IntermissionFactory START_LEVEL_INTERMISSION_GAME_STATE WAIT_LEVEL_INTERMISSION_GAME_STATE SHOW_RESULTS_LEVEL_INTERMISSION_GAME_STATE SHOW_HIGH_SCORE_LEVEL_INTERMISSION_GAME_STATE
var IntermissionFactory__sinit int64 = 0
var IntermissionFactory__sv_instance int64 = 0
func IntermissionFactory__sget_instance() int64 {
    IntermissionFactory__clinit()
    return IntermissionFactory__sv_instance
    return 0
}
func IntermissionFactory__sset_instance(v int64) int64 {
    IntermissionFactory__clinit()
    IntermissionFactory__sv_instance = v
    return v
    return 0
}
func IntermissionFactory__clinit() int64 {
    if (IntermissionFactory__sinit != 0) {
        return 0
    }
    IntermissionFactory__sinit = 1
    Object__clinit()
    IntermissionFactory__sv_instance = IntermissionFactory__new_0()
    return 0
    return 0
}
func IntermissionFactory__initFields(this int64) int64 {
    IntermissionFactory__uset_START_LEVEL_INTERMISSION_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_8a5bebea4a10, "START_LEVEL_INTERMISSION_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    IntermissionFactory__uset_WAIT_LEVEL_INTERMISSION_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_060465edb1f8, "WAIT_LEVEL_INTERMISSION_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    IntermissionFactory__uset_SHOW_RESULTS_LEVEL_INTERMISSION_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_a4c355806711, "SHOW_RESULTS_LEVEL_INTERMISSION_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    IntermissionFactory__uset_SHOW_HIGH_SCORE_LEVEL_INTERMISSION_GAME_STATE(this, jm_createGameState_1__hS(GameStateFactory__s_getInstance_0(), jr_literal(&jls_9343a2d31cf7, "SHOW_HIGH_SCORE_LEVEL_INTERMISSION_GAME_STATE")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func IntermissionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return IntermissionFactory__initFields(this)
    return 0
}
func IntermissionFactory__new_0() int64 {
    IntermissionFactory__clinit()
    var this int64 = jnew(jcid_IntermissionFactory, jsize_IntermissionFactory)
    _ = this
    IntermissionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func IntermissionFactory__s_getInstance_0() int64 {
    IntermissionFactory__clinit()
        return IntermissionFactory__sget_instance()
    return 0
    return 0
}
var jls_8a5bebea4a10 int64 = 0
var jls_060465edb1f8 int64 = 0
var jls_a4c355806711 int64 = 0
var jls_9343a2d31cf7 int64 = 0

