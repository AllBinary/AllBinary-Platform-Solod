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

// jclass PlayerTypesFactory extends Object
// jfield PlayerTypesFactory PLAYER_TYPE_ONE PLAYER_TYPE_TWO PLAYER_TYPE_THREE
var PlayerTypesFactory__sinit int64 = 0
var PlayerTypesFactory__sv_SINGLETON int64 = 0
func PlayerTypesFactory__sget_SINGLETON() int64 {
    PlayerTypesFactory__clinit()
    return PlayerTypesFactory__sv_SINGLETON
    return 0
}
func PlayerTypesFactory__sset_SINGLETON(v int64) int64 {
    PlayerTypesFactory__clinit()
    PlayerTypesFactory__sv_SINGLETON = v
    return v
    return 0
}
func PlayerTypesFactory__clinit() int64 {
    if (PlayerTypesFactory__sinit != 0) {
        return 0
    }
    PlayerTypesFactory__sinit = 1
    Object__clinit()
    PlayerTypesFactory__sv_SINGLETON = PlayerTypesFactory__new_0()
    return 0
    return 0
}
func PlayerTypesFactory__initFields(this int64) int64 {
    PlayerTypesFactory__uset_PLAYER_TYPE_ONE(this, PlayerType__new_2(jr_literal(&jls_2a68620919b5, "Player Type One"), 0))
    if (jexc != 0) {
        return 0
    }
    PlayerTypesFactory__uset_PLAYER_TYPE_TWO(this, PlayerType__new_2(jr_literal(&jls_0c5d59dc1e50, "Player Type Two"), 1))
    if (jexc != 0) {
        return 0
    }
    PlayerTypesFactory__uset_PLAYER_TYPE_THREE(this, PlayerType__new_2(jr_literal(&jls_36ec26937713, "Player Type Three"), 2))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlayerTypesFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PlayerTypesFactory__initFields(this)
    return 0
}
func PlayerTypesFactory__new_0() int64 {
    PlayerTypesFactory__clinit()
    var this int64 = jnew(jcid_PlayerTypesFactory, jsize_PlayerTypesFactory)
    _ = this
    PlayerTypesFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerTypesFactory__s_getInstance_0() int64 {
    PlayerTypesFactory__clinit()
        return PlayerTypesFactory__sget_SINGLETON()
    return 0
    return 0
}
var jls_2a68620919b5 int64 = 0
var jls_0c5d59dc1e50 int64 = 0
var jls_36ec26937713 int64 = 0

