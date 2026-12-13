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
// jpackage org.allbinary.game.input

// jclass GameInputStrings extends Object
// jfield GameInputStrings PROCESS_INPUT KEY_PRESSED KEY_RELEASED KEY_REPEATED ON_PRESS_GAME_KEY ON_DOWN_GAME_KEY ON_UP_GAME_KEY NO_KEY ADD_KEY_EVENT REMOVE_KEY_EVENT STRAFE_LEFT STRAFE_RIGHT PROCESS_MOTION_INPUT UDPATE_CURRENT_TOUCH_INPUT_FACTORY ENABLE_PLAYER_GAME_INPUTS ENABLE_PLAYER_GAME_INPUT
var GameInputStrings__sinit int64 = 0
var GameInputStrings__sv_instance int64 = 0
func GameInputStrings__sget_instance() int64 {
    GameInputStrings__clinit()
    return GameInputStrings__sv_instance
    return 0
}
func GameInputStrings__sset_instance(v int64) int64 {
    GameInputStrings__clinit()
    GameInputStrings__sv_instance = v
    return v
    return 0
}
func GameInputStrings__clinit() int64 {
    if (GameInputStrings__sinit != 0) {
        return 0
    }
    GameInputStrings__sinit = 1
    Object__clinit()
    GameInputStrings__sv_instance = GameInputStrings__new_0()
    return 0
    return 0
}
func GameInputStrings__initFields(this int64) int64 {
    GameInputStrings__uset_PROCESS_INPUT(this, jr_literal(&jls_6a686752d5b2, "processInput"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_KEY_PRESSED(this, jr_literal(&jls_aca363afed77, "keyPressed"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_KEY_RELEASED(this, jr_literal(&jls_9e74084cbf59, "keyReleased"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_KEY_REPEATED(this, jr_literal(&jls_50788df8c34d, "keyRepeated"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ON_PRESS_GAME_KEY(this, jr_literal(&jls_7127cfca8c3a, "onPressGameKeyEvent"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ON_DOWN_GAME_KEY(this, jr_literal(&jls_a539d3717117, "onDownGameKeyEvent"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ON_UP_GAME_KEY(this, jr_literal(&jls_61614cd7fb39, "onUpGameKeyEvent"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_NO_KEY(this, jr_literal(&jls_54b7759b5002, "Key Code Not Mapped For Game: "))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ADD_KEY_EVENT(this, jr_literal(&jls_646a840576b3, "addGameKeyEvent"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_REMOVE_KEY_EVENT(this, jr_literal(&jls_ff2b13976e39, "removeGameKeyEvent"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_STRAFE_LEFT(this, jr_literal(&jls_5fd7133955d6, "strafeLeft"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_STRAFE_RIGHT(this, jr_literal(&jls_de746aeb3cb3, "strafeRight"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_PROCESS_MOTION_INPUT(this, jr_literal(&jls_7f0fd31a7da1, "processMotionInput"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_UDPATE_CURRENT_TOUCH_INPUT_FACTORY(this, jr_literal(&jls_7ae15d2acc73, "updateCurrentTouchInputFactory"))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ENABLE_PLAYER_GAME_INPUTS(this, jr_literal(&jls_9ab10cda9860, "Enabling PlayerGameInputs: "))
    if (jexc != 0) {
        return 0
    }
    GameInputStrings__uset_ENABLE_PLAYER_GAME_INPUT(this, jr_literal(&jls_e158257e1f25, "Enabling PlayerGameInput: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInputStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameInputStrings__initFields(this)
    return 0
}
func GameInputStrings__new_0() int64 {
    GameInputStrings__clinit()
    var this int64 = jnew(jcid_GameInputStrings, jsize_GameInputStrings)
    _ = this
    GameInputStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInputStrings__s_getInstance_0() int64 {
    GameInputStrings__clinit()
        return GameInputStrings__sget_instance()
    return 0
    return 0
}
var jls_6a686752d5b2 int64 = 0
var jls_aca363afed77 int64 = 0
var jls_9e74084cbf59 int64 = 0
var jls_50788df8c34d int64 = 0
var jls_7127cfca8c3a int64 = 0
var jls_a539d3717117 int64 = 0
var jls_61614cd7fb39 int64 = 0
var jls_54b7759b5002 int64 = 0
var jls_646a840576b3 int64 = 0
var jls_ff2b13976e39 int64 = 0
var jls_5fd7133955d6 int64 = 0
var jls_de746aeb3cb3 int64 = 0
var jls_7f0fd31a7da1 int64 = 0
var jls_7ae15d2acc73 int64 = 0
var jls_9ab10cda9860 int64 = 0
var jls_e158257e1f25 int64 = 0

