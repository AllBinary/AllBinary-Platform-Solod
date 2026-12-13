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

// jclass GameTypeFactory extends Object
// jfield GameTypeFactory NULL_GAME_TYPE_ARRAY NONE SINGLE_PLAYER MULTI_PLAYER BOT
var GameTypeFactory__sinit int64 = 0
var GameTypeFactory__sv_instance int64 = 0
func GameTypeFactory__sget_instance() int64 {
    GameTypeFactory__clinit()
    return GameTypeFactory__sv_instance
    return 0
}
func GameTypeFactory__sset_instance(v int64) int64 {
    GameTypeFactory__clinit()
    GameTypeFactory__sv_instance = v
    return v
    return 0
}
func GameTypeFactory__clinit() int64 {
    if (GameTypeFactory__sinit != 0) {
        return 0
    }
    GameTypeFactory__sinit = 1
    Object__clinit()
    GameTypeFactory__sv_instance = GameTypeFactory__new_0()
    return 0
    return 0
}
func GameTypeFactory__initFields(this int64) int64 {
    GameTypeFactory__uset_NULL_GAME_TYPE_ARRAY(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    GameTypeFactory__uset_NONE(this, GameType__new_1(jgetf_NULL_STRING(StringUtil__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    GameTypeFactory__uset_SINGLE_PLAYER(this, GameType__new_1(jr_literal(&jls_c751f8f4df81, "Single Player")))
    if (jexc != 0) {
        return 0
    }
    GameTypeFactory__uset_MULTI_PLAYER(this, GameType__new_1(jr_literal(&jls_26cf8595bf75, "Multi Player")))
    if (jexc != 0) {
        return 0
    }
    GameTypeFactory__uset_BOT(this, GameType__new_1(jr_literal(&jls_3a29559eaa7b, "Artificial Player")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameTypeFactory__initFields(this)
    return 0
}
func GameTypeFactory__new_0() int64 {
    GameTypeFactory__clinit()
    var this int64 = jnew(jcid_GameTypeFactory, jsize_GameTypeFactory)
    _ = this
    GameTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameTypeFactory__s_getInstance_0() int64 {
    GameTypeFactory__clinit()
        return GameTypeFactory__sget_instance()
    return 0
    return 0
}
var jls_c751f8f4df81 int64 = 0
var jls_26cf8595bf75 int64 = 0
var jls_3a29559eaa7b int64 = 0

